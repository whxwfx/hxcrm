package cache

import (
	"crypto/tls"
	"testing"

	"github.com/redis/go-redis/v9"
)

func TestRedisTLSConfig(t *testing.T) {
	cfg := NewConfig()
	WithTLS(true)(cfg)
	client := newRedisClient(cfg).(*redis.Client)
	opts := client.Options()
	if opts == nil || opts.TLSConfig == nil || opts.TLSConfig.MinVersion != tls.VersionTLS12 {
		t.Fatal("tls config missing")
	}
	plain := newRedisClient(NewConfig()).(*redis.Client)
	if plain.Options().TLSConfig != nil {
		t.Fatal("tls should stay off by default")
	}
}
