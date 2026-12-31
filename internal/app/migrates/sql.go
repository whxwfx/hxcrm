package migrates

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"gorm.io/gorm"
)

func migrationVersions(files fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}
	var versions []string
	for _, entry := range entries {
		if name, ok := strings.CutSuffix(entry.Name(), ".up.sql"); ok && !entry.IsDir() {
			versions = append(versions, name)
		}
	}
	if len(versions) == 0 {
		return nil, fmt.Errorf("no migrations found")
	}
	return versions, nil
}

func applySQL(tx *gorm.DB, files fs.FS, versions []string) ([]string, bool, error) {
	if err := tx.Exec("CREATE TABLE IF NOT EXISTS schema_migrations (version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())").Error; err != nil {
		return nil, false, err
	}
	var recorded []string
	if err := tx.Table("schema_migrations").Pluck("version", &recorded).Error; err != nil {
		return nil, false, err
	}
	done := make(map[string]bool, len(recorded))
	for _, v := range recorded {
		done[v] = true
	}
	var legacy bool
	// HXCRM 从 Catalog 开始编号。独立的 users 表不能证明这些迁移已经执行。
	// 仅旧版自定义迁移集沿用原有 AutoMigrate 兼容逻辑。
	if len(done) == 0 && !slices.Contains(versions, "000001_catalog") {
		if err := tx.Raw("SELECT to_regclass(current_schema() || '.users') IS NOT NULL").Scan(&legacy).Error; err != nil {
			return nil, false, err
		}
	}
	var applied []string
	for _, v := range versions {
		if done[v] {
			continue
		}
		// Legacy AutoMigrate covered only versions 1–18.
		if !legacy || v >= "000019_" {
			body, err := fs.ReadFile(files, v+".up.sql")
			if err != nil {
				return nil, false, err
			}
			// Pass verbatim SQL, including PostgreSQL operators, to the transaction.
			if _, err = tx.Statement.ConnPool.ExecContext(tx.Statement.Context, string(body)); err != nil {
				return nil, false, fmt.Errorf("migration %s: %w", v, err)
			}
			applied = append(applied, v)
		}
		if err := tx.Exec("INSERT INTO schema_migrations (version) VALUES (?)", v).Error; err != nil {
			return nil, false, err
		}
	}
	return applied, legacy, nil
}
