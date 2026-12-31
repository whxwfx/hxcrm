package cache

import (
	"context"
	"errors"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/sony/gobreaker"
)

type stubGetClient struct {
	redis.UniversalClient
	err error
}

func (s stubGetClient) Get(ctx context.Context, key string) *redis.StringCmd {
	cmd := redis.NewStringCmd(ctx, "get", key)
	if s.err != nil {
		cmd.SetErr(s.err)
	}
	return cmd
}

func testRedisBreaker() *gobreaker.CircuitBreaker {
	return gobreaker.NewCircuitBreaker(gobreaker.Settings{
		Name: "RedisCache",
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= 5
		},
		IsSuccessful: redisCallOK,
	})
}

func TestGetMissDoesNotOpenCircuit(t *testing.T) {
	r := &RedisCache{
		client:  stubGetClient{err: redis.Nil},
		breaker: testRedisBreaker(),
	}
	ctx := context.Background()
	for i := 0; i < 8; i++ {
		got, err := r.Get(ctx, "rbacx:ver")
		if err != nil {
			t.Fatalf("miss %d: %v", i, err)
		}
		if got != nil {
			t.Fatalf("miss %d: got %q", i, got)
		}
	}
}

func TestGetFailureOpensCircuit(t *testing.T) {
	r := &RedisCache{
		client:  stubGetClient{err: errors.New("connection refused")},
		breaker: testRedisBreaker(),
	}
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		if _, err := r.Get(ctx, "k"); err == nil {
			t.Fatalf("call %d: expected error", i)
		}
	}
	_, err := r.Get(ctx, "k")
	if !errors.Is(err, gobreaker.ErrOpenState) {
		t.Fatalf("expected open circuit, got %v", err)
	}
}
