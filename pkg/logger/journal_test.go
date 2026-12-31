package logger

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestJournalTailAfterRotationAndRestart(t *testing.T) {
	now := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "service.events.jsonl")
	open := func() *Journal {
		j, err := openJournal(path, 1, 0, func() time.Time { return now })
		if err != nil {
			t.Fatal(err)
		}
		return j
	}
	j := open()
	for i := range 14 {
		if i == 12 {
			now = now.Add(time.Second)
		}
		if err := j.Append(now, zap.Int("index", i)); err != nil {
			t.Fatal(err)
		}
	}
	if err := j.Close(); err != nil {
		t.Fatal(err)
	}
	j = open()
	defer j.Close()
	want := 13
	if err := j.Recent(func(line json.RawMessage) bool {
		var rec struct {
			Index int
			At    time.Time
		}
		if json.Unmarshal(line, &rec) != nil || rec.At.IsZero() || rec.Index != want {
			t.Fatalf("want %d: %s", want, line)
		}
		want--
		return want >= 3
	}); err != nil || want != 2 {
		t.Fatalf("next=%d err=%v", want, err)
	}
}

func TestJournalPartialAndSplitLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.jsonl")
	data := "{\"n\":1}\ninvalid\n{\"n\":2,\"value\":\"" + strings.Repeat("x", 40000) + "\"}\n{\"n\":"
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	want := 2
	_, err := readTail(path, func(line json.RawMessage) bool {
		var r struct{ N int }
		if json.Unmarshal(line, &r) != nil || r.N != want {
			t.Fatal("invalid record order")
		}
		want--
		return true
	})
	if err != nil || want != 0 {
		t.Fatalf("next=%d err=%v", want, err)
	}
}

func TestJournalResumesAfterInterruptedWrite(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	if err := os.WriteFile(filepath.Join(dir, "test-"+now.Format(time.DateOnly)+".jsonl"), []byte(`{"n":`), 0600); err != nil {
		t.Fatal(err)
	}
	j, err := openJournal(filepath.Join(dir, "test.jsonl"), 1024, 0, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err := j.Append(now, zap.Int("n", 1)); err != nil {
		t.Fatal(err)
	}
	count := 0
	if err := j.Recent(func(line json.RawMessage) bool { count++; return true }); err != nil || count != 1 {
		t.Fatal(count, err)
	}
}
