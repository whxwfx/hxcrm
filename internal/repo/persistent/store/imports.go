package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type ImportSourceReaderStore struct{ db *gorm.DB }

func NewImportSourceReader(db *gorm.DB) *ImportSourceReaderStore { return &ImportSourceReaderStore{db} }

type ImportSourceWriterStore struct{ db *gorm.DB }

func NewImportSourceWriter(db *gorm.DB) *ImportSourceWriterStore { return &ImportSourceWriterStore{db} }

type ImportReaderStore struct{ db *gorm.DB }

func NewImportReader(db *gorm.DB) *ImportReaderStore { return &ImportReaderStore{db} }

type ImportMatcherStore struct{ db *gorm.DB }

func NewImportMatcher(db *gorm.DB) *ImportMatcherStore { return &ImportMatcherStore{db} }

type ImportWriterStore struct{ db *gorm.DB }

func NewImportWriter(db *gorm.DB) *ImportWriterStore { return &ImportWriterStore{db} }

type ImportQueueStore struct{ db *gorm.DB }

func NewImportQueue(db *gorm.DB) *ImportQueueStore { return &ImportQueueStore{db} }

type ImportReviewWriterStore struct{ db *gorm.DB }

func NewImportReviewWriter(db *gorm.DB) *ImportReviewWriterStore { return &ImportReviewWriterStore{db} }

type ImportRollbackStore struct{ db *gorm.DB }

func NewImportRollback(db *gorm.DB) *ImportRollbackStore { return &ImportRollbackStore{db} }

func (s *ImportSourceWriterStore) InsertSource(ctx context.Context, v *entity.ImportSource) error {
	return directoryError(s.db.WithContext(ctx).Create(v).Error)
}

func (s *ImportSourceReaderStore) GetSource(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*entity.ImportSource, error) {
	var src entity.ImportSource
	err := visible[entity.ImportSource](s.db.WithContext(ctx), a).Where("id=?", id).Take(&src).Error
	return &src, directoryError(err)
}

func (s *ImportSourceReaderStore) ListSources(ctx context.Context, a spec.AccessScope, q spec.PageQuery) (*spec.ListResult[entity.ImportSource], error) {
	return page[entity.ImportSource](visible[entity.ImportSource](s.db.WithContext(ctx), a), q, "created_at DESC,id")
}

func (s *ImportReaderStore) ListBatches(ctx context.Context, a spec.AccessScope, q spec.PageQuery) (*spec.ListResult[entity.ImportBatch], error) {
	return page[entity.ImportBatch](visible[entity.ImportBatch](s.db.WithContext(ctx), a), q, "created_at DESC,id")
}

func (s *ImportReaderStore) GetBatch(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.ImportView, error) {
	// 批次进度和五类行数读取同一快照，避免轮询时跨越一次分段提交。
	var result *spec.ImportView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		result, err = readBatch(tx, a, id)
		return err
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return result, directoryError(err)
}

func readBatch(db *gorm.DB, a spec.AccessScope, id uuid.UUID) (*spec.ImportView, error) {
	v := spec.ImportView{Counts: map[string]int64{"create": 0, "update": 0, "skip": 0, "review": 0, "failed": 0, "pending": 0}}
	if err := visible[entity.ImportBatch](db, a).Where("id=?", id).Take(&v.Batch).Error; err != nil {
		return nil, directoryError(err)
	}
	var count int64
	if err := visible[entity.ImportBatch](db, a).Where("source_id=? AND fingerprint=? AND created_at<?", v.Batch.SourceID, v.Batch.Fingerprint, v.Batch.CreatedAt).Count(&count).Error; err != nil {
		return nil, directoryError(err)
	}
	v.Repeat = count > 0
	// 预览按计划对账，提交后只统计已持久化的实际结果。
	col := "result"
	if v.Batch.State == "preview" {
		col = "plan"
	}
	var groups []struct {
		Outcome string
		N       int64
	}
	if err := db.Model(&entity.ImportRow{}).Where("batch_id=?", id).Select(col + " AS outcome, count(*) AS n").Group(col).Scan(&groups).Error; err != nil {
		return nil, directoryError(err)
	}
	for _, g := range groups {
		if g.Outcome == "" {
			g.Outcome = "pending"
		}
		v.Counts[g.Outcome] = g.N
	}
	return &v, nil
}

func rowsOf(db *gorm.DB, a spec.AccessScope, id uuid.UUID) *gorm.DB {
	batches := visible[entity.ImportBatch](db, a).Select("id").Where("id=?", id)
	return db.Model(&entity.ImportRow{}).Where("batch_id IN (?)", batches)
}

func (s *ImportReaderStore) GetRow(ctx context.Context, a spec.AccessScope, id uuid.UUID, no int) (*entity.ImportRow, error) {
	var row entity.ImportRow
	err := rowsOf(s.db.WithContext(ctx), a, id).Where("row_no=?", no).Take(&row).Error
	return &row, directoryError(err)
}

func (s *ImportReaderStore) ListRows(ctx context.Context, a spec.AccessScope, q spec.ImportRowQuery) (*spec.ListResult[entity.ImportRow], error) {
	db := s.db.WithContext(ctx)
	var b entity.ImportBatch
	if err := visible[entity.ImportBatch](db, a).Where("id=?", q.BatchID).Take(&b).Error; err != nil {
		return nil, directoryError(err)
	}
	var source entity.ImportSource
	if err := db.Where("id=?", b.SourceID).Take(&source).Error; err != nil {
		return nil, directoryError(err)
	}
	rows := db.Model(&entity.ImportRow{}).Where("batch_id=?", q.BatchID)
	if !source.ExpiresAt.After(time.Now()) {
		rows = rows.Omit("raw")
	}
	if q.Result != "" {
		switch {
		case q.Result == "rollback_review":
			rows = rows.Where("rollback='review'")
		case b.State == "preview":
			rows = rows.Where("plan=?", q.Result)
		default:
			rows = rows.Where("result=?", q.Result)
		}
	}
	return page[entity.ImportRow](rows, q.PageQuery, "row_no")
}

func (s *ImportMatcherStore) FindCodes(ctx context.Context, org uuid.UUID, codes []string) (spec.MatchView, error) {
	view := spec.MatchView{ByCode: make(map[string]entity.Business), Occupied: make(map[string]bool)}
	if len(codes) == 0 {
		return view, nil
	}
	db := s.db.WithContext(ctx)
	var entries []entity.Business
	if err := db.Where("org_id=? AND status <> 'rolled_back' AND code IN ?", org, codes).Find(&entries).Error; err != nil {
		return view, directoryError(err)
	}
	for _, b := range entries {
		view.ByCode[b.Code] = b
	}
	// 唯一性检查只对输入代码返回占用标志，不加载其他组织档案。
	var taken []string
	if err := db.Model(&entity.Business{}).Where("org_id<>? AND status <> 'rolled_back' AND code IN ?", org, codes).Pluck("code", &taken).Error; err != nil {
		return view, directoryError(err)
	}
	for _, code := range taken {
		view.Occupied[code] = true
	}
	return view, nil
}

func (s *ImportMatcherStore) GetTarget(ctx context.Context, org, id uuid.UUID) (*entity.Business, error) {
	var b entity.Business
	err := s.db.WithContext(ctx).Where("org_id=? AND id=? AND status='active'", org, id).Take(&b).Error
	return &b, directoryError(err)
}

func (s *ImportWriterStore) InsertBatch(ctx context.Context, b *entity.ImportBatch, rows []entity.ImportRow) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(b).Error; err != nil {
			return err
		}
		return tx.CreateInBatches(rows, 500).Error
	}))
}

func (s *ImportWriterStore) SetState(ctx context.Context, a spec.AccessScope, id uuid.UUID, state string) error {
	db := s.db.WithContext(ctx)
	q := visible[entity.ImportBatch](db, a).Where("id=? AND owner_id=?", id, a.ActorID)
	if state == "processing" {
		sources := db.Model(&entity.ImportSource{}).Select("id").Where("expires_at>?", time.Now())
		q = q.Where("state IN ? AND source_id IN (?)", []string{"preview", "paused"}, sources)
	} else {
		q = q.Where("state='processing'")
	}
	return changed(q.Updates(map[string]any{"state": state, "run_id": uuid.New(), "request_id": a.RequestID, "message": ""}))
}
