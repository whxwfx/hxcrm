package database

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// MySQLConnection 用于 MySQL 数据库的连接
type MySQLConnection struct{}

// Open 打开 MySQL 数据库连接
func (m *MySQLConnection) Open(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		PrepareStmt: true,
	})
	return db, err
}
