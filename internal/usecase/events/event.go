package events

import "maps"

// Event 事件接口。
// 事件创建后应保持不可变，避免多个处理器之间产生数据竞争。
type Event interface {
	// EventType 返回事件类型。
	EventType() string

	// Payload 返回事件负载。负载建议使用值类型，发布后不要修改其内部引用。
	Payload() any

	// Meta 返回事件元数据的副本。
	Meta() map[string]any
}

// cloneMeta 浅拷贝元数据。空 map 返回 nil。
func cloneMeta(src map[string]any) map[string]any {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]any, len(src))
	maps.Copy(dst, src)
	return dst
}
