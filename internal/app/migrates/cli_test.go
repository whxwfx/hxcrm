package migrates

import (
	"os"
	"testing"
)

func TestRunCLIRequiresDSNAndRejectsArgs(t *testing.T) {
	orig := os.Args
	t.Cleanup(func() { os.Args = orig })
	os.Args = []string{"migrate", "down"}
	if got := RunCLI(); got != 2 {
		t.Fatalf("args exit = %d", got)
	}
	os.Args = []string{"migrate"}
	t.Setenv("DATABASE_DSN", "")
	if got := RunCLI(); got != 2 {
		t.Fatalf("missing dsn exit = %d", got)
	}
}
