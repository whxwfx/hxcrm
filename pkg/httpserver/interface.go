package httpserver

type HttpServer interface {
	Start()
	Notify() <-chan error
	Shutdown() error
}
