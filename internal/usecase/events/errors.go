package events

import "errors"

var (
	// ErrInvalidEvent 事件无效。
	ErrInvalidEvent = errors.New("invalid event")

	// ErrInvalidEventType 事件类型无效。
	ErrInvalidEventType = errors.New("invalid event type")

	// ErrInvalidHandler 事件处理器无效。
	ErrInvalidHandler = errors.New("invalid event handler")

	// ErrAlreadyStarted 事件总线已经启动。
	ErrAlreadyStarted = errors.New("event bus already started")

	// ErrNotStarted 事件总线尚未启动。
	ErrNotStarted = errors.New("event bus not started")

	// ErrAlreadyClosed 事件总线已经关闭。
	ErrAlreadyClosed = errors.New("event bus already closed")

	// ErrHandlerNotFound 未找到事件处理器。
	ErrHandlerNotFound = errors.New("event handler not found")
)
