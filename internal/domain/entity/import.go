package entity

import (
	"time"

	"github.com/google/uuid"
)

type ImportSource struct {
	DirectoryRecord `gorm:"embedded"`
	Permission      string
	Purpose         string
	Mapping         JSONB
	ExpiresAt       time.Time
}

func (ImportSource) TableName() string { return "crm_import_sources" }

type ImportBatch struct {
	ID           uuid.UUID
	OrgID        uuid.UUID
	OwnerID      uuid.UUID
	SourceID     uuid.UUID
	Fingerprint  string
	CollectedAt  time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	State        string
	Total        int
	Processed    int
	Message      string
	RequestID    string
	RunID        *uuid.UUID
	RolledBackBy *uuid.UUID
}

func (ImportBatch) TableName() string { return "crm_import_batches" }

type ImportRow struct {
	BatchID         uuid.UUID `gorm:"primaryKey"`
	RowNo           int       `gorm:"primaryKey;autoIncrement:false"`
	Raw             JSONB
	Fingerprint     string
	Plan            string
	Result          string
	Reason          string
	BusinessID      *uuid.UUID
	ExpectedVersion int64
	WrittenVersion  int64
	Decision        string
	ReviewedBy      *uuid.UUID
	ReviewNote      string
	ReviewedAt      *time.Time
	Rollback        string
}

func (ImportRow) TableName() string { return "crm_import_rows" }
