package i18n

import (
	"context"

	"golang.org/x/text/language"
)

// Supported 的第一个是默认语言。没有语言头时回退到它。
var Supported = []string{"zh", "en"}

const DefaultLang = "zh"

var matcher = language.NewMatcher([]language.Tag{
	language.Chinese,
	language.English,
})

// Match 解析 ?lang= 或 Accept-Language，返回受支持的语言。
func Match(raw string) string {
	tags, _, _ := language.ParseAcceptLanguage(raw)
	_, idx, _ := matcher.Match(tags...)
	if idx < 0 || idx >= len(Supported) {
		return DefaultLang
	}
	return Supported[idx]
}

type key struct{}

func With(ctx context.Context, lang string) context.Context {
	return context.WithValue(ctx, key{}, lang)
}

func From(ctx context.Context) string {
	if ctx == nil {
		return DefaultLang
	}
	if lang, ok := ctx.Value(key{}).(string); ok && lang != "" {
		return lang
	}
	return DefaultLang
}
