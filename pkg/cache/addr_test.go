package cache

import "testing"

func TestValidateAddrAcceptsIPv6(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:6379", "localhost:6379", "[::1]:6379", "[2001:db8::1]:6380"} {
		if err := validateAddr(addr); err != nil {
			t.Errorf("%s: %v", addr, err)
		}
	}
	for _, addr := range []string{"", "::1:6379", "127.0.0.1", "127.0.0.1:0", "127.0.0.1:70000"} {
		if err := validateAddr(addr); err == nil {
			t.Errorf("%s: expected error", addr)
		}
	}
}

func TestStandaloneAddrJoinsIPv6(t *testing.T) {
	cfg := defaultOptions()
	WithStandaloneAddr("::1", 6379)(cfg)
	if len(cfg.addrs) != 1 || cfg.addrs[0] != "[::1]:6379" {
		t.Fatalf("addr %v", cfg.addrs)
	}
}
