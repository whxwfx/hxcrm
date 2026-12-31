package logger

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestRotateByDateSizeAndRestart(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 31, 23, 59, 59, 0, time.FixedZone("CST", 8*3600))
	open := func() *rotatingFile {
		t.Helper()
		f, err := openFile(filepath.Join(dir, "app.log"), 6, 0, func() time.Time { return now })
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := f.Close(); err != nil {
				t.Error(err)
			}
		})
		return f
	}
	f := open()
	write := func(s string) {
		t.Helper()
		if n, err := f.Write([]byte(s)); err != nil || n != len(s) {
			t.Fatalf("write %q: %d, %v", s, n, err)
		}
	}
	write("abc")
	write("de")
	write("fg")
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("closed")); !errors.Is(err, os.ErrClosed) {
		t.Fatal(err)
	}
	f = open()
	write("hijk")
	write("oversized")
	write("z")
	now = now.Add(time.Second)
	write("new")
	for name, want := range map[string]string{
		"app-2026-12-31.log":   "abcde",
		"app-2026-12-31.1.log": "fghijk",
		"app-2026-12-31.2.log": "oversized",
		"app-2026-12-31.3.log": "z",
		"app-2027-01-01.log":   "new",
	} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(got) != want {
			t.Errorf("%s: got %q, %v, want %q", name, got, err, want)
		}
	}
}

func TestConcurrentRotation(t *testing.T) {
	dir := t.TempDir()
	f, err := openFile(filepath.Join(dir, "app.log"), 50, 0, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			if _, err := fmt.Fprintf(f, "%04d\n", i); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, file := range files {
		b, err := os.ReadFile(filepath.Join(dir, file.Name()))
		if err != nil || len(b) > 50 {
			t.Fatalf("file size %d, err %v", len(b), err)
		}
		for _, line := range bytes.Fields(b) {
			seen[string(line)] = true
		}
	}
	for i := range 100 {
		if !seen[fmt.Sprintf("%04d", i)] {
			t.Errorf("missing record %d", i)
		}
	}
}

func TestInstallGlobalFileOnly(t *testing.T) {
	t.Chdir(t.TempDir())
	data := captureStdout(t, func() {
		oldZap, oldSlog, oldWriter := zap.L(), slog.Default(), log.Writer()
		closeLog, err := Install(Config{OutputPaths: []string{"stdout", " stderr "}})
		if err != nil {
			t.Fatal(err)
		}
		slog.Debug("filtered")
		zap.L().Debug("filtered")
		log.Print("stdlib")
		slog.Info("slog")
		zap.S().Infow("zap", "key", true)
		if err := closeLog(); err != nil {
			t.Fatal(err)
		}
		if zap.L() != oldZap || slog.Default() != oldSlog || log.Writer() != oldWriter {
			t.Fatal("global loggers not restored")
		}
	})
	files, err := filepath.Glob("logs/app-*.log")
	if err != nil || len(files) != 0 {
		t.Fatalf("stdout only should not create a fallback file: %v, %v", files, err)
	}
	lines := bytes.Split(bytes.TrimSpace(data), []byte("\n"))
	if len(lines) != 3 {
		t.Fatalf("expected three records, got %s", data)
	}
	for i, want := range []string{"stdlib", "slog", "zap"} {
		var row map[string]any
		if err := json.Unmarshal(lines[i], &row); err != nil || row["msg"] != want || row["level"] != "INFO" || row["time"] == nil {
			t.Errorf("record %q, %v", lines[i], err)
		}
	}
}

func TestInstallWritesFileAndStdoutTogether(t *testing.T) {
	dir := t.TempDir()
	var fileRecord []byte
	console := captureStdout(t, func() {
		closeLog, err := Install(Config{OutputPaths: []string{filepath.Join(dir, "app.log"), "stdout"}})
		if err != nil {
			t.Fatal(err)
		}
		slog.Info("both")
		if err := closeLog(); err != nil {
			t.Fatal(err)
		}
	})
	files, err := filepath.Glob(filepath.Join(dir, "app-*.log"))
	if err != nil || len(files) != 1 {
		t.Fatalf("log files: %v, %v", files, err)
	}
	fileRecord, err = os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(fileRecord, []byte(`"msg":"both"`)) || !bytes.Contains(console, []byte(`"msg":"both"`)) {
		t.Fatalf("file %s, stdout %s", fileRecord, console)
	}
}

func TestRotationPurgesExpiredFiles(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	f, err := openFile(filepath.Join(dir, "app.log"), 1<<20, 7*24*time.Hour, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("old\n")); err != nil {
		t.Fatal(err)
	}
	now = now.AddDate(0, 0, 8)
	if _, err := f.Write([]byte("new\n")); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "app-2026-01-01.log")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expired file still present: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "app-2026-01-09.log"))
	if err != nil || string(got) != "new\n" {
		t.Fatalf("kept file %q, %v", got, err)
	}
}

func TestParseMaxAgeDays(t *testing.T) {
	if got := ParseMaxAgeDays("7"); got != 7*24*time.Hour {
		t.Fatal(got)
	}
	for _, raw := range []string{"", "0", "-1", "abc"} {
		if got := ParseMaxAgeDays(raw); got != 0 {
			t.Fatalf("%q -> %v", raw, got)
		}
	}
}

func captureStdout(t *testing.T, fn func()) []byte {
	t.Helper()
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = write
	defer func() { os.Stdout = old }()
	fn()
	write.Close()
	data, err := io.ReadAll(read)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
