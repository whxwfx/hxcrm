package cache

import (
	"context"
	"slices"
	"testing"
	"time"
)

// 内存与 Redis 的键匹配必须一致：无通配符按前缀，有通配符按 Redis 的 glob。
func TestMemoryAndRedisKeyMatchingAgree(t *testing.T) {
	keys := []string{"user", "user:1", "user:2", "users", "other", "ab", "ac", "ad"}
	patterns := []string{"", "user", "user*", "user?", "user:*", "a[bc]", `a\d`, "nomatch"}

	mem := NewInMemoryCache()
	defer mem.Close()
	ctx := context.Background()
	for _, key := range keys {
		if err := mem.Set(ctx, key, []byte("v"), time.Hour); err != nil {
			t.Fatal(err)
		}
	}

	for _, pattern := range patterns {
		want := make([]string, 0)
		for _, key := range keys {
			redisMatch := globMatch(scanPattern(pattern), key)
			if matchKey(pattern, key) != redisMatch {
				t.Errorf("pattern %q key %q: memory %v, redis %v", pattern, key, matchKey(pattern, key), redisMatch)
			}
			if redisMatch {
				want = append(want, key)
			}
		}
		slices.Sort(want)
		got, err := mem.Keys(ctx, pattern)
		if err != nil {
			t.Fatalf("pattern %q: %v", pattern, err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("pattern %q: memory keys %v, redis rule %v", pattern, got, want)
		}
	}
}
