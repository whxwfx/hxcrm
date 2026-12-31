package events

import "context"

// Handler 事件处理器接口。
type Handler interface {
	Handle(ctx context.Context, event Event) error
}

type handlerFunc struct {
	fn func(context.Context, Event) error
}

// HandlerFunc 保留每次注册的独立身份，重复订阅与退订请传入同一返回值。
func HandlerFunc(fn func(context.Context, Event) error) Handler {
	if fn == nil {
		return nil
	}
	return &handlerFunc{fn: fn}
}
func (h *handlerFunc) Handle(ctx context.Context, event Event) error { return h.fn(ctx, event) }
