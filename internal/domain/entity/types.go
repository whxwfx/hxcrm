package entity

// 库表结构以仓库根目录 migrations 的 SQL 迁移为准。这些结构体映射行。禁止 JSON 标签。

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

// assignID fills a time-ordered UUIDv7 when the caller did not provide an id.
func assignID(id *uuid.UUID) error {
	if *id != uuid.Nil {
		return nil
	}
	v, err := uuid.NewV7()
	if err != nil {
		return err
	}
	*id = v
	return nil
}

// JSONB maps a PostgreSQL jsonb column without extra dependencies.
type JSONB []byte

func (JSONB) GormDataType() string { return "jsonb" }

func (j JSONB) Value() (driver.Value, error) {
	if len(j) == 0 {
		return "{}", nil
	}
	if !json.Valid(j) {
		return nil, fmt.Errorf("entity: invalid JSON for jsonb column")
	}
	return string(j), nil
}

func (j *JSONB) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*j = nil
	case []byte:
		*j = append((*j)[:0], v...)
	case string:
		*j = JSONB(v)
	default:
		return fmt.Errorf("entity: cannot scan %T into JSONB", src)
	}
	return nil
}
