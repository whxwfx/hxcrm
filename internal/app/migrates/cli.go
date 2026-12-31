package migrates

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// RunCLI applies forward migrations using DATABASE_DSN. It is the command-line entry.
func RunCLI() int {
	if len(os.Args) > 1 {
		fmt.Fprintln(os.Stderr, "usage: migrate")
		fmt.Fprintln(os.Stderr, "applies forward migrations only; down scripts are not executed")
		fmt.Fprintln(os.Stderr, "a manual rollback must also delete the matching schema_migrations row")
		return 2
	}
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_DSN is required")
		return 2
	}
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true,
	}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	applied, stamped, err := Apply(db)
	if stamped {
		fmt.Println("existing schema recorded")
	}
	for _, version := range applied {
		fmt.Println("applied", version)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "migration failed:", err)
		return 1
	}
	if !stamped && len(applied) == 0 {
		fmt.Println("schema is up to date")
	}
	return 0
}
