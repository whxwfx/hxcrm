package cache

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
)

const (
	UseRedis = iota + 1
	UseMemory
)

var cacheType atomic.Int32

// validateAddr 验证 Redis 地址格式，接受主机名、IPv4 和带括号的 IPv6。
func validateAddr(addr string) error {
	if addr == "" {
		return errors.New("redis address is empty")
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil || host == "" {
		return fmt.Errorf("invalid redis address format: %s", addr)
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("invalid redis address format: %s", addr)
	}
	return nil
}

func setCacheType(t int) {
	cacheType.Store(int32(t))
}
func GetCacheType() int {
	return int(cacheType.Load())
}

// scanPattern 是 Redis SCAN 使用的匹配串。没有通配符时补一个 '*'，
// 与内存实现的前缀语义对齐；已含通配符时原样交给 MATCH。
func scanPattern(pattern string) string {
	if !strings.ContainsAny(pattern, "*?[\\") {
		return pattern + "*"
	}
	return pattern
}

// matchKey：pattern 含通配符时按 glob 匹配；不含时保持旧的前缀语义，避免破坏现有调用方。
func matchKey(pattern, key string) bool {
	if !strings.ContainsAny(pattern, "*?[\\") {
		return strings.HasPrefix(key, pattern)
	}
	return globMatch(pattern, key)
}

// globMatch 实现 Redis MATCH 的 glob 语义：
//   - 匹配任意长度（含空）
//     ?  匹配任意单个字符
//     [abc] [a-z] [^a] [!a]  字符类
//     \x 转义
//
// 不把 ':' 或 '/' 当作特殊字符（与 path.Match 不同）。
func globMatch(pattern, s string) bool {
	p, str := []rune(pattern), []rune(s)
	pi, si := 0, 0
	starP, starS := -1, 0

	for si < len(str) {
		matched := false
		if pi < len(p) {
			switch p[pi] {
			case '*':
				starP, starS = pi, si
				pi++
				continue
			case '?':
				pi++
				si++
				continue
			case '[':
				ok, next, closed := matchClass(p, pi, str[si])
				if !closed {
					// 未闭合的 '[' 当作普通字符
					matched = str[si] == '['
					if matched {
						pi++
					}
				} else if ok {
					matched = true
					pi = next
				}
			case '\\':
				if pi+1 < len(p) {
					if p[pi+1] == str[si] {
						matched = true
						pi += 2
					}
				} else if str[si] == '\\' { // 末尾的反斜杠当作普通字符
					matched = true
					pi++
				}
			default:
				if p[pi] == str[si] {
					matched = true
					pi++
				}
			}
		}
		if matched {
			si++
			continue
		}
		if starP >= 0 { // 回溯：让最近的 '*' 多吞一个字符
			starS++
			pi, si = starP+1, starS
			continue
		}
		return false
	}
	for pi < len(p) && p[pi] == '*' {
		pi++
	}
	return pi == len(p)
}

// matchClass 解析 p[pi] == '[' 开始的字符类，判断 ch 是否在其中。
// 返回 (是否匹配, 字符类之后的位置, 字符类是否闭合)。
func matchClass(p []rune, pi int, ch rune) (bool, int, bool) {
	i := pi + 1
	negate := false
	if i < len(p) && (p[i] == '^' || p[i] == '!') {
		negate = true
		i++
	}
	in := false
	for i < len(p) {
		if p[i] == ']' {
			return in != negate, i + 1, true
		}
		c := p[i]
		if c == '\\' && i+1 < len(p) {
			i++
			c = p[i]
		}
		if i+2 < len(p) && p[i+1] == '-' && p[i+2] != ']' {
			lo, hi := c, p[i+2]
			if lo > hi {
				lo, hi = hi, lo
			}
			if ch >= lo && ch <= hi {
				in = true
			}
			i += 3
			continue
		}
		if ch == c {
			in = true
		}
		i++
	}
	return false, pi, false
}
