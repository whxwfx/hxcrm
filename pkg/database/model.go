package database

import (
	"gorm.io/gorm"
)

// DatabaseConnection 接口定义数据库连接的基本方法
type DatabaseConnection interface {
	Open(dsn string) (*gorm.DB, error)
}
