package task

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/pkg/logger"
)

// ExecutorType 执行器类型。
const (
	ExecutorMethod = "method"
	ExecutorHTTP   = "http"
)

// MethodHandler 已注册方法签名。
type MethodHandler func(ctx context.Context, params map[string]any) error

// MethodInfo 已注册方法描述。
type MethodInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// MethodRegistry 方法执行器注册表。
type MethodRegistry struct {
	mu       sync.RWMutex
	handlers map[string]MethodHandler
	infos    map[string]MethodInfo
}

// NewMethodRegistry 创建方法注册表。
func NewMethodRegistry() *MethodRegistry {
	return &MethodRegistry{
		handlers: make(map[string]MethodHandler),
		infos:    make(map[string]MethodInfo),
	}
}

// Register 注册方法。
func (r *MethodRegistry) Register(name, description string, handler MethodHandler) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("method name is required")
	}
	if handler == nil {
		return fmt.Errorf("method handler is nil")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.handlers[name]; exists {
		return fmt.Errorf("method %s already registered", name)
	}
	r.handlers[name] = handler
	r.infos[name] = MethodInfo{Name: name, Description: description}
	return nil
}

// MustRegister 注册方法，失败则 panic。
func (r *MethodRegistry) MustRegister(name, description string, handler MethodHandler) {
	if err := r.Register(name, description, handler); err != nil {
		panic(err)
	}
}

// Call 调用已注册方法。
func (r *MethodRegistry) Call(ctx context.Context, name string, params map[string]any) error {
	r.mu.RLock()
	handler, ok := r.handlers[name]
	r.mu.RUnlock()
	if !ok {
		return fmt.Errorf("method %s not found", name)
	}
	if params == nil {
		params = map[string]any{}
	}
	return handler(ctx, params)
}

// List 列出已注册方法。
func (r *MethodRegistry) List() []MethodInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]MethodInfo, 0, len(r.infos))
	for _, info := range r.infos {
		out = append(out, info)
	}
	return out
}

// Has 是否已注册。
func (r *MethodRegistry) Has(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.handlers[name]
	return ok
}

// MethodConfig 方法执行器配置。
type MethodConfig struct {
	MethodName string         `json:"method_name"`
	Params     map[string]any `json:"params,omitempty"`
}

// HTTPConfig HTTP 执行器配置。
type HTTPConfig struct {
	URL                 string            `json:"url"`
	Method              string            `json:"method"`
	Headers             map[string]string `json:"headers,omitempty"`
	Body                string            `json:"body,omitempty"`
	AllowPrivateNetwork bool              `json:"allow_private_network,omitempty"`
	TimeoutSeconds      int               `json:"timeout_seconds,omitempty"`
}

// ExecutorTypes 返回执行器类型列表。
func ExecutorTypes() []map[string]string {
	return []map[string]string{
		{"value": ExecutorMethod, "label": "方法"},
		{"value": ExecutorHTTP, "label": "HTTP 调用"},
	}
}

// ParseMethodConfig 解析方法配置。
func ParseMethodConfig(raw json.RawMessage) (*MethodConfig, error) {
	var cfg MethodConfig
	if len(raw) == 0 {
		return nil, fmt.Errorf("method executor_config is required")
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("invalid method executor_config: %w", err)
	}
	cfg.MethodName = strings.TrimSpace(cfg.MethodName)
	if cfg.MethodName == "" {
		return nil, fmt.Errorf("method_name is required")
	}
	return &cfg, nil
}

// ParseHTTPConfig 解析 HTTP 配置。
func ParseHTTPConfig(raw json.RawMessage) (*HTTPConfig, error) {
	var cfg HTTPConfig
	if len(raw) == 0 {
		return nil, fmt.Errorf("http executor_config is required")
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("invalid http executor_config: %w", err)
	}
	cfg.URL = strings.TrimSpace(cfg.URL)
	cfg.Method = strings.ToUpper(strings.TrimSpace(cfg.Method))
	if cfg.URL == "" {
		return nil, fmt.Errorf("url is required")
	}
	if cfg.Method == "" {
		cfg.Method = http.MethodPost
	}
	switch cfg.Method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
	default:
		return nil, fmt.Errorf("unsupported http method %s", cfg.Method)
	}
	return &cfg, nil
}

// ValidateHTTP 在存储前校验静态配置，域名解析结果在实际拨号时再检查。
func ValidateHTTP(cfg *HTTPConfig) error {
	if cfg == nil {
		return fmt.Errorf("http config is nil")
	}
	u, err := url.Parse(cfg.URL)
	if err != nil {
		return fmt.Errorf("invalid url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("unsupported url scheme %s", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("url host is required")
	}
	if u.User != nil || u.Fragment != "" || cfg.TimeoutSeconds < 0 || cfg.TimeoutSeconds > 86400 {
		return fmt.Errorf("invalid HTTP target or timeout")
	}
	if !cfg.AllowPrivateNetwork {
		lower := strings.TrimSuffix(strings.ToLower(host), ".")
		if lower == "localhost" || strings.HasSuffix(lower, ".localhost") || lower == "metadata.google.internal" || strings.Contains(host, "%") {
			return fmt.Errorf("private network host is not allowed")
		}
		if ip := net.ParseIP(host); ip != nil && isPrivateIP(ip) {
			return fmt.Errorf("private network address is not allowed")
		}
	}
	return nil
}

// 只允许对实际连接的公网地址拨号，不经代理或跟随重定向。
var publicClient = &http.Client{
	Transport: &http.Transport{DialContext: (&net.Dialer{ControlContext: func(_ context.Context, _, address string, _ syscall.RawConn) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return err
		}
		if ip := net.ParseIP(host); ip == nil || isPrivateIP(ip) {
			return fmt.Errorf("private network address is not allowed")
		}
		return nil
	}}).DialContext, IdleConnTimeout: 90 * time.Second},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type HTTPStatusError int

func (s HTTPStatusError) Error() string { return fmt.Sprintf("http status %d", int(s)) }

func RunHTTP(ctx context.Context, cfg *HTTPConfig) error {
	if err := ValidateHTTP(cfg); err != nil {
		return err
	}
	client := publicClient
	if cfg.AllowPrivateNetwork {
		client = &http.Client{CheckRedirect: publicClient.CheckRedirect, Transport: privateTransport}
	}
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var body io.Reader
	if cfg.Body != "" {
		body = bytes.NewBufferString(cfg.Body)
	}
	req, err := http.NewRequestWithContext(reqCtx, cfg.Method, cfg.URL, body)
	if err != nil {
		return err
	}
	for k, v := range cfg.Headers {
		req.Header.Set(k, v)
	}
	if cfg.Body != "" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := logger.DoHTTP(client, req, "scheduled_task")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return HTTPStatusError(resp.StatusCode)
	}
	return nil
}

var privateTransport = &http.Transport{IdleConnTimeout: 90 * time.Second}

var reservedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"), netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("2001::/23"), netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("3fff::/20"),
}

func isPrivateIP(ip net.IP) bool {
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return true
	}
	addr = addr.Unmap()
	if addr.Is6() && addr.As16()[0]>>5 != 1 {
		return true
	} // IPv6 global unicast 2000::/3
	for _, prefix := range reservedPrefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	if !ip.IsGlobalUnicast() || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return true
	}
	// 云元数据常见地址
	if ip4 := ip.To4(); ip4 != nil {
		if ip4[0] == 0 || ip4[0] >= 240 || (ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127) || (ip4[0] == 169 && ip4[1] == 254) {
			return true
		}
	}
	return false
}
