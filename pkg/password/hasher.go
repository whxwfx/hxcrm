// Package password implements Argon2id hashing (PHC format) and the password policy.
package password

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/text/unicode/norm"

	"github.com/whxwfx/hxgoai-scaffold/pkg/secret"
)

// Params are Argon2id cost parameters. Memory is in KiB.
type Params struct {
	Memory  uint32
	Time    uint32
	Threads uint8
	SaltLen uint32
	KeyLen  uint32
}

// DefaultParams: 64 MiB, 3 passes, 2 lanes. Expect roughly 50-100 ms and 64 MiB per hash; benchmark on
// production hardware and tune. Concurrency is capped by the hasher so a login flood cannot exhaust memory.
var DefaultParams = Params{Memory: 64 * 1024, Time: 3, Threads: 2, SaltLen: 16, KeyLen: 32}

// Hasher 是密码哈希器。
type Hasher interface {
	Hash(ctx context.Context, pw secret.Secret) (string, error)
	// Verify reports whether pw matches encoded, and whether the stored hash should be upgraded.
	Verify(ctx context.Context, encoded string, pw secret.Secret) (ok bool, needsRehash bool, err error)
	// DummyVerify burns the same work as a real verification (used when the account does not exist).
	DummyVerify(ctx context.Context, pw secret.Secret)
}

// Argon2id 是Argon2id密码哈希器。
type Argon2id struct {
	p      Params
	pepper []byte
	sem    chan struct{}
	dummy  string
}

// 实现Hasher接口
var _ Hasher = (*Argon2id)(nil)

// NewArgon2id builds a hasher. pepper is optional (HMAC-SHA256 over the password before Argon2id); keep it in a
// KMS/secret store, never in the database. maxConcurrent bounds simultaneous hashes.
// 创建Argon2id密码哈希器
func NewArgon2id(p Params, pepper []byte, maxConcurrent int) (*Argon2id, error) {
	if p.Memory < 8*1024 || p.Time < 1 || p.Threads < 1 || p.SaltLen < 16 || p.KeyLen < 16 {
		return nil, errors.New("password: argon2id parameters too weak")
	}
	if maxConcurrent < 1 {
		maxConcurrent = 1
	}
	h := &Argon2id{p: p, pepper: pepper, sem: make(chan struct{}, maxConcurrent)}
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	d, err := h.Hash(context.Background(), secretFromHex(buf))
	if err != nil {
		return nil, err
	}
	h.dummy = d
	return h, nil
}

// 材料
func (h *Argon2id) material(pw secretValue) []byte {
	b := []byte(norm.NFKC.String(pw.Reveal()))
	if len(h.pepper) == 0 {
		return b
	}
	m := hmac.New(sha256.New, h.pepper)
	m.Write(b)
	return m.Sum(nil)
}

// 获取
func (h *Argon2id) acquire(ctx context.Context) error {
	select {
	case h.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// 释放
func (h *Argon2id) release() { <-h.sem }

// 哈希
func (h *Argon2id) Hash(ctx context.Context, pw secret.Secret) (string, error) {
	if err := h.acquire(ctx); err != nil {
		return "", err
	}
	defer h.release()
	salt := make([]byte, h.p.SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey(h.material(pw), salt, h.p.Time, h.p.Memory, h.p.Threads, h.p.KeyLen)
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, h.p.Memory, h.p.Time, h.p.Threads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// 验证
func (h *Argon2id) Verify(ctx context.Context, encoded string, pw secret.Secret) (bool, bool, error) {
	p, salt, want, err := decode(encoded)
	if err != nil {
		return false, false, err
	}
	if err := h.acquire(ctx); err != nil {
		return false, false, err
	}
	defer h.release()
	got := argon2.IDKey(h.material(pw), salt, p.Time, p.Memory, p.Threads, uint32(len(want)))
	if subtle.ConstantTimeCompare(got, want) != 1 {
		return false, false, nil
	}
	needs := p.Memory != h.p.Memory || p.Time != h.p.Time || p.Threads != h.p.Threads ||
		uint32(len(salt)) != h.p.SaltLen || uint32(len(want)) != h.p.KeyLen
	return true, needs, nil
}

// 虚拟验证
func (h *Argon2id) DummyVerify(ctx context.Context, pw secret.Secret) {
	// 未知账户也要付出和真实验证一样的哈希成本，避免用耗时枚举账户。匹配结果没有意义。
	if _, _, err := h.Verify(ctx, h.dummy, pw); err != nil && ctx.Err() == nil {
		slog.ErrorContext(ctx, "password dummy verify failed", "error", err)
	}
}

var errBadHash = errors.New("password: malformed argon2id hash")

func decode(encoded string) (Params, []byte, []byte, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return Params{}, nil, nil, errBadHash
	}
	var v int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &v); err != nil || v != argon2.Version {
		return Params{}, nil, nil, errBadHash
	}
	var p Params
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.Memory, &p.Time, &p.Threads); err != nil {
		return Params{}, nil, nil, errBadHash
	}
	// Bound parameters read from storage so a corrupted row cannot trigger a huge allocation.
	if p.Memory < 8 || p.Memory > 1<<20 || p.Time < 1 || p.Time > 20 || p.Threads < 1 {
		return Params{}, nil, nil, errBadHash
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < 8 {
		return Params{}, nil, nil, errBadHash
	}
	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(key) < 16 {
		return Params{}, nil, nil, errBadHash
	}
	return p, salt, key, nil
}

// secretValue is satisfied by secret.Secret; the alias keeps material() independent of the concrete type.
type secretValue interface{ Reveal() string }

func secretFromHex(b []byte) secret.Secret { return secret.Secret(hex.EncodeToString(b)) }
