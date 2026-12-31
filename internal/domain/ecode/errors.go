package ecode

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"regexp"
	"runtime"

	"github.com/whxwfx/hxgoai-scaffold/pkg/i18n"
)

// Kind 是错误类别。传输层只按类别映射 HTTP/gRPC 状态，不解析原因字符串。
type Kind string

const (
	InvalidArgument Kind = "invalid_argument"
	Conflict        Kind = "conflict"
	NotFound        Kind = "not_found"
	Forbidden       Kind = "forbidden"
	RateLimited     Kind = "rate_limited"
	Unauthenticated Kind = "unauthenticated"
	Precondition    Kind = "failed_precondition"
	Internal        Kind = "internal"
)

// Code 是对外数字码。具体值由登记表分配，调用方使用 Kind 和 Reason。
type Code int

type entry struct {
	Kind   Kind
	Reason string
	HTTP   int
	Msg    map[string]string
}

type reasonKey struct {
	Kind   Kind
	Reason string
}

var (
	registry = map[Code]entry{}
	byReason = map[reasonKey]Code{}
)

var placeholder = regexp.MustCompile(`\{(\w+)\}`)

// msg 登记一种错误的中文和英文文案。模板里用 {name} 做占位符。
func msg(zh, en string) map[string]string {
	return map[string]string{i18n.DefaultLang: zh, "en": en}
}

// define 登记一条业务错误。同一类别下的原因只能登记一次。
func define(code Code, kind Kind, reason, zh, en string) {
	defineHTTP(code, kind, reason, statusOfKind(kind), zh, en)
}

// defineHTTP 登记一条业务错误，并指定与类别默认值不同的 HTTP 状态。
func defineHTTP(code Code, kind Kind, reason string, status int, zh, en string) {
	if _, ok := registry[code]; ok {
		panic(fmt.Sprintf("ecode: duplicate code %d", code))
	}
	item := entry{Kind: kind, Reason: reason, HTTP: status, Msg: msg(zh, en)}
	if prev, ok := byReason[reasonKey{kind, reason}]; ok {
		panic(fmt.Sprintf("ecode: duplicate reason %s/%s (codes %d and %d)", kind, reason, prev, code))
	}
	put(code, item)
}

func put(code Code, item entry) {
	registry[code] = item
	if item.Kind != "" && item.Reason != "" {
		byReason[reasonKey{item.Kind, item.Reason}] = code
	}
}

func render(tmpl string, params map[string]string) string {
	if tmpl == "" || len(params) == 0 {
		return tmpl
	}
	return placeholder.ReplaceAllStringFunc(tmpl, func(m string) string {
		if v, ok := params[m[1:len(m)-1]]; ok {
			return v
		}
		return m
	})
}

func lookup(c Code) entry {
	item, ok := registry[c]
	if !ok || len(item.Msg) == 0 {
		item = registry[ErrCodeInternalError]
	}
	return item
}

// StatusOf 返回错误码对应的 HTTP 状态码。
func StatusOf(c Code) int {
	item := lookup(c)
	if item.HTTP == 0 {
		return http.StatusInternalServerError
	}
	return item.HTTP
}

// MetaOf 返回 HTTP 状态码和指定语言、已代入参数的文案。语言缺失时回退默认语言。
func MetaOf(c Code, lang string, params map[string]string) (status int, text string) {
	item := lookup(c)
	status = item.HTTP
	if status == 0 {
		status = http.StatusInternalServerError
	}
	tmpl := item.Msg[lang]
	if tmpl == "" {
		tmpl = item.Msg[i18n.DefaultLang]
	}
	if tmpl == "" {
		fallback := registry[ErrCodeInternalError]
		tmpl = fallback.Msg[lang]
		if tmpl == "" {
			tmpl = fallback.Msg[i18n.DefaultLang]
		}
	}
	return status, render(tmpl, params)
}

// AppError 是全项目的应用错误。Kind 决定协议状态，Reason 是登记过的稳定原因，Code 是对外数字码。
// Msg 和 Op 只进日志。Params 会代入对外文案，不要放内部信息。
type AppError struct {
	Kind   Kind
	Reason string
	Code   Code
	Op     string
	Msg    string
	Err    error
	Params map[string]string
	pc     uintptr
}

func (e *AppError) Error() string {
	if e.Op == "" {
		s := string(e.Kind)
		switch {
		case e.Reason != "":
			s += ": " + e.Reason
		case e.Msg != "":
			s += ": " + e.Msg
		}
		if e.Err != nil {
			s += ": " + e.Err.Error()
		}
		return s
	}
	s := fmt.Sprintf("[%s %s]", e.Op, e.Location())
	if e.Kind != "" {
		s += " " + string(e.Kind)
	}
	if e.Reason != "" {
		s += " " + e.Reason
	}
	if e.Msg != "" && e.Msg != e.Reason {
		s += " " + e.Msg
	}
	if e.Err != nil {
		s += " <- " + e.Err.Error()
	}
	return s
}

func (e *AppError) Unwrap() error { return e.Err }

// Location 在需要时才把 pc 解析为文件:行号。
func (e *AppError) Location() string {
	if e == nil || e.pc == 0 {
		return "unknown"
	}
	f, _ := runtime.CallersFrames([]uintptr{e.pc}).Next()
	if f.File == "" {
		return "unknown"
	}
	return fmt.Sprintf("%s:%d", filepath.Base(f.File), f.Line)
}

func caller() uintptr {
	var pcs [1]uintptr
	if runtime.Callers(3, pcs[:]) == 0 {
		return 0
	}
	return pcs[0]
}

// E 在错误源头创建。msg 只用于日志。
func E(op string, code Code, msg string, err error) error {
	return bind(&AppError{Code: code, Op: op, Msg: msg, Err: err, pc: caller()})
}

// New 按类别和已登记原因创建错误。未登记的原因记 Error 日志，并返回该类别的通用数字码。
func New(kind Kind, reason string) *AppError {
	code, ok := byReason[reasonKey{kind, reason}]
	if !ok {
		slog.Error("ecode unregistered reason", "kind", kind, "reason", reason)
		code = defaultCode(kind)
	}
	return &AppError{Kind: kind, Reason: reason, Code: code, pc: caller()}
}

// WrapReason 按类别和原因包装下层错误。
func WrapReason(kind Kind, reason string, err error) *AppError {
	e := New(kind, reason)
	e.Err = err
	return e
}

// Wrap 在上层补一层上下文，类别、原因和数字码沿用下层。
func Wrap(op, msg string, err error) error {
	if err == nil {
		return nil
	}
	e := &AppError{Code: classify(err), Op: op, Msg: msg, Err: err, pc: caller()}
	if ae, ok := errors.AsType[*AppError](err); ok {
		e.Kind = ae.Kind
		e.Reason = ae.Reason
		e.Code = ae.Code
	}
	return bind(e)
}

// WrapCode 在上层把技术错误改写成已登记的数字码。
func WrapCode(op string, code Code, msg string, err error) error {
	return bind(&AppError{Code: code, Op: op, Msg: msg, Err: err, pc: caller()})
}

func bind(e *AppError) *AppError {
	item, ok := registry[e.Code]
	if !ok {
		if e.Kind == "" {
			e.Kind = Internal
		}
		return e
	}
	if e.Kind == "" {
		e.Kind = item.Kind
	}
	if e.Reason == "" {
		e.Reason = item.Reason
	}
	return e
}

// With 给错误附加文案参数，键值成对传入：With(err, "name", name)。
func With(err error, kv ...any) error {
	var ae *AppError
	if !errors.As(err, &ae) {
		return err
	}
	if ae.Params == nil {
		ae.Params = make(map[string]string, len(kv)/2)
	}
	for i := 0; i+1 < len(kv); i += 2 {
		ae.Params[fmt.Sprint(kv[i])] = fmt.Sprint(kv[i+1])
	}
	return err
}

// ParamsOf 收集整条错误链上的参数，外层覆盖内层。
func ParamsOf(err error) map[string]string {
	var chain []*AppError
	for e := err; e != nil; e = errors.Unwrap(e) {
		if ae, ok := e.(*AppError); ok {
			chain = append(chain, ae)
		}
	}
	out := map[string]string{}
	for i := len(chain) - 1; i >= 0; i-- {
		for k, v := range chain[i].Params {
			out[k] = v
		}
	}
	return out
}

// CodeOf 取出错误链上的对外数字码。不是 AppError 时视为内部错误。
func CodeOf(err error) Code {
	var ae *AppError
	if errors.As(err, &ae) {
		return ae.Code
	}
	return ErrCodeInternalError
}

// KindOf 取出错误类别。不是 AppError 时视为内部错误。
func KindOf(err error) Kind {
	var ae *AppError
	if errors.As(err, &ae) && ae.Kind != "" {
		return ae.Kind
	}
	return Internal
}

// IsKind 判断错误链上是否有指定类别。
func IsKind(err error, kind Kind) bool {
	var ae *AppError
	return errors.As(err, &ae) && ae.Kind == kind
}

// ClientText 返回写给调用方的状态码和当前语言文案。
func ClientText(err error, lang string) (status int, text string) {
	if lang == "" {
		lang = i18n.DefaultLang
	}
	return MetaOf(CodeOf(err), lang, ParamsOf(err))
}

func statusOfKind(kind Kind) int {
	switch kind {
	case InvalidArgument:
		return http.StatusBadRequest
	case Unauthenticated:
		return http.StatusUnauthorized
	case Forbidden:
		return http.StatusForbidden
	case NotFound:
		return http.StatusNotFound
	case Conflict:
		return http.StatusConflict
	case Precondition:
		return http.StatusPreconditionFailed
	case RateLimited:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}

func defaultCode(kind Kind) Code {
	switch kind {
	case InvalidArgument:
		return ErrCodeInvalidRequest
	case Conflict:
		return ErrCodeConflict
	case NotFound:
		return ErrCodeNotFound
	case Forbidden:
		return ErrCodeForbidden
	case RateLimited:
		return ErrCodeRateLimited
	case Unauthenticated:
		return ErrCodeUnauthorized
	case Precondition:
		return ErrCodePrecondition
	default:
		return ErrCodeInternalError
	}
}
