// Package persistent 提供持久化适配。
//
// store 实现实体仓储，简单读写直接使用 GORM。涉及多实体的事务可委托 tx，
// 通用查询条件由 reader 构造。cached 负责数据库结果的缓存和回源。
// 实现子包不反向依赖 repo 根包。
package persistent
