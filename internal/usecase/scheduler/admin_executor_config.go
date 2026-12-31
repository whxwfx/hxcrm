package scheduler

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	pkgtask "github.com/whxwfx/hxgoai-scaffold/pkg/task"
)

// 自定义请求头默认为秘密。只有列出的非凭证字段可回显。
func publicHeader(name string) bool {
	switch strings.ToLower(name) {
	case "accept", "content-type", "x-trace":
		return true
	}
	return false
}

const hiddenQuery = "__redacted__"

func publicTarget(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Fragment != "" {
		return ""
	}
	if u.RawQuery != "" {
		u.RawQuery = hiddenQuery
	}
	u.Path = redactSecretPath(u.Path)
	u.RawPath = ""
	return u.String()
}

// 路径段达到令牌长度且不像普通单词时整段隐藏，避免把凭据写进管理视图。
func redactSecretPath(path string) string {
	if path == "" {
		return path
	}
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if looksLikeSecretSegment(part) {
			parts[i] = hiddenQuery
		}
	}
	return strings.Join(parts, "/")
}

func looksLikeSecretSegment(part string) bool {
	if len(part) < 16 {
		return false
	}
	alnum, other := 0, 0
	for _, r := range part {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			alnum++
		case r == '-' || r == '_' || r == '.' || r == '~':
		default:
			other++
		}
	}
	return other == 0 && alnum >= 16
}

func redactExecutorConfig(executorType string, raw json.RawMessage) json.RawMessage {
	if strings.ToLower(strings.TrimSpace(executorType)) != pkgtask.ExecutorHTTP || len(raw) == 0 {
		return append(json.RawMessage(nil), raw...)
	}
	cfg, err := pkgtask.ParseHTTPConfig(raw)
	if err != nil {
		return nil
	}
	cfg.URL = publicTarget(cfg.URL)
	for key := range cfg.Headers {
		if !publicHeader(key) {
			cfg.Headers[key] = ""
		}
	}
	if cfg.Body != "" {
		cfg.Body = ""
	}
	out, err := json.Marshal(cfg)
	if err != nil {
		return nil
	}
	return out
}

// mergeExecutorConfig 在更新 HTTP 配置时保留省略的认证头和请求体。方法配置整段替换。
func mergeExecutorConfig(oldType, newType string, oldRaw, newRaw json.RawMessage) (json.RawMessage, error) {
	if strings.ToLower(strings.TrimSpace(newType)) != pkgtask.ExecutorHTTP {
		return append(json.RawMessage(nil), newRaw...), nil
	}
	var incoming map[string]json.RawMessage
	if err := json.Unmarshal(newRaw, &incoming); err != nil {
		return nil, fmt.Errorf("invalid http executor_config: %w", err)
	}
	oldCfg, _ := pkgtask.ParseHTTPConfig(oldRaw)
	if oldCfg == nil || strings.ToLower(oldType) != pkgtask.ExecutorHTTP {
		oldCfg = &pkgtask.HTTPConfig{}
	}
	// 旧凭据只能用于同一个目标，禁止大小写不同的重复键改变最终目标。
	for key := range incoming {
		if key != strings.ToLower(key) {
			return nil, fmt.Errorf("invalid HTTP config key %q", key)
		}
	}
	target, err := pkgtask.ParseHTTPConfig(newRaw)
	if err != nil {
		return nil, err
	}
	// 仅在编辑同一目标的脱敏视图时还原原始查询串。
	if target.URL == publicTarget(oldCfg.URL) && target.URL != oldCfg.URL {
		incoming["url"], err = json.Marshal(oldCfg.URL)
		if err != nil {
			return nil, err
		}
		target.URL = oldCfg.URL
	}
	if target.URL != oldCfg.URL {
		return json.Marshal(incoming)
	}
	if _, ok := incoming["headers"]; !ok {
		if incoming == nil {
			incoming = map[string]json.RawMessage{}
		}
		if len(oldCfg.Headers) > 0 {
			raw, err := json.Marshal(oldCfg.Headers)
			if err != nil {
				return nil, err
			}
			incoming["headers"] = raw
		}
	} else if len(oldCfg.Headers) > 0 {
		var headers map[string]string
		if err := json.Unmarshal(incoming["headers"], &headers); err != nil {
			return nil, fmt.Errorf("invalid http headers: %w", err)
		}
		if headers == nil {
			headers = map[string]string{}
		}
		for key, value := range oldCfg.Headers {
			if publicHeader(key) {
				continue
			}
			if headers[key] == "" {
				headers[key] = value
			}
		}
		raw, err := json.Marshal(headers)
		if err != nil {
			return nil, err
		}
		incoming["headers"] = raw
	}
	if body, ok := incoming["body"]; (!ok || string(body) == `""`) && oldCfg.Body != "" {
		raw, err := json.Marshal(oldCfg.Body)
		if err != nil {
			return nil, err
		}
		incoming["body"] = raw
	}
	return json.Marshal(incoming)
}
