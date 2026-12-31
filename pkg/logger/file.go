package logger

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Each base path belongs to one process. Rotate between records, never within one.
type rotatingFile struct {
	mu        sync.Mutex
	base, ext string
	limit     int64
	maxAge    time.Duration
	now       func() time.Time

	file *os.File
	day  string
	part int
	size int64
}

func openFile(path string, limit int64, maxAge time.Duration, now func() time.Time) (*rotatingFile, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return nil, err
	}
	ext := filepath.Ext(path)
	f := &rotatingFile{base: strings.TrimSuffix(path, ext), ext: ext, limit: limit, maxAge: maxAge, now: now}
	if err := f.rotate(now().Format(time.DateOnly), 0); err != nil {
		return nil, err
	}
	return f, nil
}

// Resume the highest part after a restart, even if earlier parts were archived.
func (f *rotatingFile) lastPart(day string) (int, error) {
	entries, err := os.ReadDir(filepath.Dir(f.base))
	if err != nil {
		return 0, err
	}
	prefix := filepath.Base(f.base) + "-" + day + "."
	last := 0
	for _, e := range entries {
		name, ok := strings.CutPrefix(e.Name(), prefix)
		if !ok {
			continue
		}
		number, ok := strings.CutSuffix(name, f.ext)
		if !ok {
			continue
		}
		if n, err := strconv.Atoi(number); err == nil && n > last {
			last = n
		}
	}
	return last, nil
}

func (f *rotatingFile) rotate(day string, incoming int64) error {
	part := f.part + 1
	if day != f.day {
		var err error
		part, err = f.lastPart(day)
		if err != nil {
			return err
		}
	}
	for {
		name := f.base + "-" + day
		if part > 0 {
			name += fmt.Sprintf(".%d", part)
		}
		next, err := os.OpenFile(name+f.ext, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		info, err := next.Stat()
		if err != nil {
			next.Close()
			return err
		}
		if info.Size() > 0 && incoming > f.limit-info.Size() {
			if err := next.Close(); err != nil {
				return err
			}
			part++
			continue
		}
		old := f.file
		f.file, f.day, f.part, f.size = next, day, part, info.Size()
		f.purge()
		if old != nil {
			return old.Close()
		}
		return nil
	}
}

// purge 删除早于保留期的分卷。日期取文件名而不是修改时间，和按天滚动的切分一致。
// 保留期为零表示不清理。当前正在写入的分卷日期不早于截止日，不会被删掉。
func (f *rotatingFile) purge() {
	if f.maxAge <= 0 {
		return
	}
	cutoff := f.now().Add(-f.maxAge).Format(time.DateOnly)
	dir := filepath.Dir(f.base)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	prefix := filepath.Base(f.base) + "-"
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		name, ok := strings.CutPrefix(entry.Name(), prefix)
		if !ok {
			continue
		}
		name, ok = strings.CutSuffix(name, f.ext)
		if !ok {
			continue
		}
		day, _, _ := strings.Cut(name, ".")
		if _, err := time.Parse(time.DateOnly, day); err != nil || day >= cutoff {
			continue
		}
		_ = os.Remove(filepath.Join(dir, entry.Name()))
	}
}

func (f *rotatingFile) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.file == nil {
		return 0, os.ErrClosed
	}
	day := f.now().Format(time.DateOnly)
	if day != f.day || (f.size > 0 && int64(len(p)) > f.limit-f.size) {
		if err := f.rotate(day, int64(len(p))); err != nil {
			return 0, err
		}
	}
	n, err := f.file.Write(p)
	f.size += int64(n)
	return n, err
}

func (f *rotatingFile) Sync() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.file == nil {
		return os.ErrClosed
	}
	return f.file.Sync()
}

func (f *rotatingFile) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.file == nil {
		return nil
	}
	err := errors.Join(f.file.Sync(), f.file.Close())
	f.file = nil
	return err
}
