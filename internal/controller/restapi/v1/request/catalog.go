package request

// CatalogEntryQuery 读取目录条目。
type CatalogEntryQuery struct {
	ID string `form:"id" json:"id"`
}
