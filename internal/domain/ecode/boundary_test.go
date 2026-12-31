package ecode

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestPublicErrors(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
	}{
		{E("op", ErrCodeMissingFile, "secret", nil), 400},
		{E("op", ErrCodeFailedToUpload, "secret", nil), 400},
		{fmt.Errorf("secret: %w", &pgconn.PgError{Code: "23505"}), 409},
		{Wrap("op", "secret", &pgconn.PgError{Code: "23514"}), 400},
		{Wrap("op", "secret", &pgconn.PgError{Code: "23502"}), 400},
		{&pgconn.PgError{Code: "08006", Message: "secret"}, 500},
		{E("op", ErrCodeNotFound, "secret", nil), 404},
	} {
		for _, lang := range []string{"zh", "en"} {
			status, msg := ClientText(Adopt("test", tc.err), lang)
			if status != tc.status || msg == "" || strings.Contains(msg, "secret") {
				t.Errorf("status %d, message %q", status, msg)
			}
		}
	}
}
