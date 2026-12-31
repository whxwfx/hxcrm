// Package secret provides a string type that never prints itself: logs, JSON and fmt all see "***".
package secret

import "log/slog"

type Secret string

func (Secret) String() string               { return "***" }
func (Secret) GoString() string             { return "secret.Secret(***)" }
func (Secret) MarshalJSON() ([]byte, error) { return []byte(`"***"`), nil }
func (Secret) MarshalText() ([]byte, error) { return []byte("***"), nil }
func (Secret) LogValue() slog.Value         { return slog.StringValue("***") }

// Reveal returns the underlying value. Call it only at the point of use (hashing, comparing).
func (s Secret) Reveal() string { return string(s) }
