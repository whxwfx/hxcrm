package entity

// CatalogEntry 是示例切片的落库结构。禁止 JSON 标签。
type CatalogEntry struct {
	ID        string `gorm:"primaryKey;size:64"`
	Title     string `gorm:"size:256;not null"`
	Published bool   `gorm:"not null;default:false"`
}

func (CatalogEntry) TableName() string { return "catalog_entries" }
