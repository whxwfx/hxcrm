package spec

// CatalogEntryQuery 按标识读取已发布目录条目。
type CatalogEntryQuery struct {
	ID string
}

// CatalogEntryView 是目录条目的跨层输出。
type CatalogEntryView struct {
	ID    string
	Title string
}
