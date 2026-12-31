package cm

import "time"

type Option func(*CacheManager)

func WithTTL(ttl time.Duration) Option {
	return func(cm *CacheManager) {
		cm.TTL = ttl
	}
}

func WithMaxRetries(maxRetries int) Option {
	return func(cm *CacheManager) {
		cm.MaxRetries = maxRetries
	}
}

func WithRetryDelay(retryDelay time.Duration) Option {
	return func(cm *CacheManager) {
		cm.RetryDelay = retryDelay
	}
}
