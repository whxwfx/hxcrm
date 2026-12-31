package ecode

func init() {
	define(ErrCodeInvalidCatalogID, InvalidArgument, "invalid_catalog_id", "目录条目标识无效", "Invalid catalog entry ID")
	define(ErrCodeCatalogEntryNotFound, NotFound, "catalog_entry_not_found", "目录条目不存在", "Catalog entry not found")
}
