package cache

import (
	"context"
	"testing"

	"github.com/redis/go-redis/v9"
)

func TestOpenMemoryHasNoRedis(t *testing.T) {
	opened, err := Open(WithEnabled("memory"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = opened.Close() })
	if opened.Redis != nil {
		t.Fatal("memory cache must not expose redis")
	}
	if err := opened.Cache.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := opened.Close(); err != nil {
		t.Fatal(err)
	}
	if err := opened.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestOpenRedisReturnsSharedClient(t *testing.T) {
	opened, err := Open(WithEnabled("redis"), WithStandaloneAddr("127.0.0.1", 6379))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = opened.Close() })
	client, ok := opened.Redis.(*redis.Client)
	if !ok || client == nil {
		t.Fatalf("redis client %T", opened.Redis)
	}
	rc, ok := opened.Cache.(*RedisCache)
	if !ok {
		t.Fatalf("cache type %T", opened.Cache)
	}
	if rc.Client() != opened.Redis {
		t.Fatal("cache and redis must share one client")
	}
}
