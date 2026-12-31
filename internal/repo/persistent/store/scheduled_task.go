package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/pkg/secretbox"
)

type ScheduledTaskStore struct {
	db   *gorm.DB
	keys *secretbox.KeyRing
}

func NewScheduledTaskStore(db *gorm.DB) *ScheduledTaskStore {
	return &ScheduledTaskStore{db: db}
}

func NewEncryptedScheduledTaskStore(db *gorm.DB, keys *secretbox.KeyRing) *ScheduledTaskStore {
	return &ScheduledTaskStore{db: db, keys: keys}
}

const protectedTaskPrefix = "secretbox:v1:"

type protectedTask struct {
	Key        string
	Ciphertext []byte
}

func (r *ScheduledTaskStore) protect(row *entity.ScheduledTask) (*entity.ScheduledTask, error) {
	copy := *row
	if !strings.EqualFold(strings.TrimSpace(row.ExecutorType), "http") {
		return &copy, nil
	}
	if r.keys == nil {
		return &copy, nil
	}
	ct, key, err := r.keys.Seal([]byte(row.ExecutorConfig), []byte("scheduled_tasks:"+row.Name))
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(protectedTask{Key: key, Ciphertext: ct})
	if err != nil {
		return nil, err
	}
	copy.ExecutorConfig = protectedTaskPrefix + string(raw)
	return &copy, nil
}

func (r *ScheduledTaskStore) open(row *entity.ScheduledTask) error {
	if !strings.HasPrefix(row.ExecutorConfig, protectedTaskPrefix) {
		return nil
	}
	if r.keys == nil {
		return errors.New("HTTP task decryption key is required")
	}
	var p protectedTask
	if err := json.Unmarshal([]byte(strings.TrimPrefix(row.ExecutorConfig, protectedTaskPrefix)), &p); err != nil {
		return err
	}
	plain, err := r.keys.Open(p.Ciphertext, p.Key, []byte("scheduled_tasks:"+row.Name))
	if err != nil {
		return err
	}
	row.ExecutorConfig = string(plain)
	return nil
}

func (r *ScheduledTaskStore) List(ctx context.Context) ([]entity.ScheduledTask, error) {
	var out []entity.ScheduledTask
	if err := r.db.WithContext(ctx).Order("name").Find(&out).Error; err != nil {
		return nil, err
	}
	for i := range out {
		if err := r.open(&out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *ScheduledTaskStore) Get(ctx context.Context, name string) (*entity.ScheduledTask, error) {
	var row entity.ScheduledTask
	err := r.db.WithContext(ctx).Where("name = ?", name).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := r.open(&row); err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *ScheduledTaskStore) Create(ctx context.Context, row *entity.ScheduledTask) error {
	stored, err := r.protect(row)
	if err != nil {
		return err
	}
	if err = r.db.WithContext(ctx).Create(stored).Error; err != nil {
		return err
	}
	row.CreatedAt, row.UpdatedAt = stored.CreatedAt, stored.UpdatedAt
	return nil
}

func (r *ScheduledTaskStore) Update(ctx context.Context, row *entity.ScheduledTask) error {
	stored, err := r.protect(row)
	if err != nil {
		return err
	}
	db := r.db.WithContext(ctx).Model(stored)
	if !row.UpdatedAt.IsZero() {
		db = db.Where("updated_at = ?", row.UpdatedAt)
	}
	res := db.Select("*").Omit("name", "created_at").Updates(stored)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return errors.New("task changed concurrently")
	}
	row.UpdatedAt = stored.UpdatedAt
	return nil
}

func (r *ScheduledTaskStore) Delete(ctx context.Context, name string) error {
	return r.db.WithContext(ctx).Where("name = ?", name).Delete(&entity.ScheduledTask{}).Error
}

func (r *ScheduledTaskStore) CreateIfAbsent(ctx context.Context, row *entity.ScheduledTask) (bool, error) {
	stored, err := r.protect(row)
	if err != nil {
		return false, err
	}
	res := r.db.WithContext(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "name"}}, DoNothing: true}).Create(stored)
	return res.RowsAffected == 1, res.Error
}

// EncryptLegacy 就地加密仍以明文保存的 HTTP 任务配置。
// 已加密的行跳过，重复执行不改写；只更新配置列，不触碰 updated_at，避免扰动调度版本。
// 没有密钥时无法加密，明文保持原样可读。
func (r *ScheduledTaskStore) EncryptLegacy(ctx context.Context) (int, error) {
	if r.keys == nil {
		return 0, nil
	}
	var rows []entity.ScheduledTask
	err := r.db.WithContext(ctx).
		Where("lower(executor_type) = ? AND executor_config NOT LIKE ?", "http", protectedTaskPrefix+"%").
		Find(&rows).Error
	if err != nil {
		return 0, err
	}
	done := 0
	for i := range rows {
		stored, err := r.protect(&rows[i])
		if err != nil {
			return done, err
		}
		res := r.db.WithContext(ctx).Model(&entity.ScheduledTask{}).
			Where("name = ? AND executor_config = ?", rows[i].Name, rows[i].ExecutorConfig).
			UpdateColumn("executor_config", stored.ExecutorConfig)
		if res.Error != nil {
			return done, res.Error
		}
		done += int(res.RowsAffected)
	}
	return done, nil
}

// ClaimRun serializes cron slots across instances. A stale or disabled task
// cannot be claimed while its runtime configuration is being reconciled.
func (r *ScheduledTaskStore) ClaimRun(ctx context.Context, name string, version, slot time.Time, token uuid.UUID, lease time.Duration) (bool, error) {
	db := r.db.WithContext(ctx).Model(&entity.ScheduledTask{}).Where("name = ? AND enabled", name)
	if version.IsZero() {
		db = db.Where("updated_at IS NULL")
	} else {
		db = db.Where("updated_at = ?", version)
	}
	set := map[string]any{}
	if !slot.IsZero() {
		db = db.Where("last_claim_at IS NULL OR last_claim_at < ?", slot)
		set["last_claim_at"] = slot
	}
	if lease > 0 {
		db = db.Where("claim_until IS NULL OR claim_until <= now()")
		set["claim_until"] = gorm.Expr("now() + ? * interval '1 second'", int64(lease/time.Second))
		set["claim_owner"] = token
	}
	if len(set) == 0 {
		var n int64
		err := db.Count(&n).Error
		return n == 1, err
	}
	result := db.UpdateColumns(set)
	return result.RowsAffected == 1, result.Error
}

func (r *ScheduledTaskStore) ReleaseRun(ctx context.Context, name string, token uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&entity.ScheduledTask{}).Where("name=? AND claim_owner=?", name, token).UpdateColumns(map[string]any{"claim_owner": nil, "claim_until": nil}).Error
}
