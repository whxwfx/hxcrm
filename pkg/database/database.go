package database

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// New 创建新的数据库连接
func New(opts ...Option) (*gorm.DB, error) {
	cfg := DefaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	db, err := chooseDB(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	if cfg.DebugSQLEnabled {
		db = db.Debug()
	}
	if err := setDBConns(cfg, db); err != nil {
		return nil, err
	}

	return db, nil
}

// Close 关闭数据库连接
func CloseDB(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("sql close fatal:%w", err)
	}
	return sqlDB.Close()
}

// setDBConns 设置数据库连接池参数
func setDBConns(cfg *config, db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to connect database: %w", err)
	}

	maxIdle := cfg.MaxIdleConns
	maxOpen := cfg.MaxOpenConns
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	sqlDB.SetMaxIdleConns(maxIdle)
	sqlDB.SetMaxOpenConns(maxOpen)
	if cfg.MaxLifetime > 0 {
		sqlDB.SetConnMaxLifetime(cfg.MaxLifetime)
	}

	return nil
}

// chooseDB 选择数据库连接
func chooseDB(cfg *config) (*gorm.DB, error) {
	dbConnection := detectConnectionType(cfg.DSN)
	db, err := dbConnection.Open(cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	return db, nil
}

// detectConnectionType 检测数据库连接类型
func detectConnectionType(dsn string) DatabaseConnection {
	switch {
	case strings.HasPrefix(dsn, "mysql://") || strings.Contains(dsn, "@tcp("):
		return &MySQLConnection{}

	case strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://"):
		return &PostgreSQLConnection{}

	case strings.HasPrefix(dsn, "host=") || strings.Contains(dsn, "host ="):
		// 检测 libpq 格式的 PostgreSQL DSN (host=localhost user=postgres ...)
		return &PostgreSQLConnection{}

	default:
		return rejectedConnection{}
	}
}

type rejectedConnection struct{}

func (rejectedConnection) Open(dsn string) (*gorm.DB, error) {
	return nil, fmt.Errorf("unsupported database dsn, sqlite is disabled")
}
