// Package migrates upgrades PostgreSQL using embedded SQL files.
package migrates

import (
	"fmt"
	"io/fs"
	"os"

	"github.com/whxwfx/hxgoai-scaffold/migrations"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	_, _, err := Apply(db)
	return err
}

// Apply commits the upgrade and its version records together.
func Apply(db *gorm.DB) ([]string, bool, error) {
	if db == nil || db.Dialector == nil || db.Dialector.Name() != "postgres" {
		return nil, false, fmt.Errorf("migrate requires postgres")
	}
	var files fs.FS = migrations.Up
	if dir := os.Getenv("MIGRATIONS_DIR"); dir != "" {
		files = os.DirFS(dir)
	}
	versions, err := migrationVersions(files)
	if err != nil {
		return nil, false, err
	}
	var applied []string
	var stamped bool
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext('hxgoai-scaffold.migrate'), hashtext(current_schema()))").Error; err != nil {
			return err
		}
		var err error
		applied, stamped, err = applySQL(tx, files, versions)
		return err
	})
	if err != nil {
		return nil, false, fmt.Errorf("migrate: %w", err)
	}
	return applied, stamped, nil
}
