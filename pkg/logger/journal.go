package logger

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Journal is a machine-readable stream next to the primary application log.
// Reads use independent descriptors and never block the writer on disk scans.
type Journal struct {
	file *rotatingFile
	core zapcore.Core
}

func OpenJournal(cfg Config, stream string) (*Journal, error) {
	if stream == "" || filepath.Base(stream) != stream || strings.ContainsAny(stream, "/\\") {
		return nil, fmt.Errorf("invalid log stream")
	}
	base := filePaths(cfg.OutputPaths)[0]
	path := strings.TrimSuffix(base, filepath.Ext(base)) + "." + stream + ".jsonl"
	if cfg.MaxSizeMB == 0 {
		cfg.MaxSizeMB = 100
	}
	if cfg.MaxSizeMB < 0 || cfg.MaxSizeMB > math.MaxInt64>>20 {
		return nil, fmt.Errorf("invalid journal size")
	}
	return openJournal(path, cfg.MaxSizeMB<<20, cfg.MaxAge, time.Now)
}

func openJournal(path string, limit int64, maxAge time.Duration, now func() time.Time) (*Journal, error) {
	f, err := openFile(path, limit, maxAge, now)
	if err != nil {
		return nil, err
	}
	// Preserve a truncated record after a crash and isolate the next write.
	if f.size > 0 {
		if err := finishLine(f); err != nil {
			_ = f.Close()
			return nil, err
		}
	}
	enc := zapcore.NewJSONEncoder(zapcore.EncoderConfig{TimeKey: "at", EncodeTime: zapcore.RFC3339NanoTimeEncoder})
	return &Journal{file: f, core: zapcore.NewCore(enc, f, zap.InfoLevel)}, nil
}

func finishLine(f *rotatingFile) error {
	r, err := os.Open(f.file.Name())
	if err != nil {
		return err
	}
	defer r.Close()
	var last [1]byte
	if _, err = r.ReadAt(last[:], f.size-1); err != nil {
		return err
	}
	if last[0] != '\n' {
		_, err = f.Write([]byte{'\n'})
	}
	return err
}

// Append returns write errors to the caller instead of Zap's default stderr sink.
func (j *Journal) Append(at time.Time, fields ...zap.Field) error {
	return j.core.Write(zapcore.Entry{Time: at, Level: zap.InfoLevel}, fields)
}

func (j *Journal) Close() error { return j.file.Close() }

type segment struct {
	path, day string
	part      int
}

func (j *Journal) segments() ([]segment, error) {
	dir := filepath.Dir(j.file.base)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var list []segment
	prefix := filepath.Base(j.file.base) + "-"
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		name, ok := strings.CutPrefix(e.Name(), prefix)
		if !ok {
			continue
		}
		name, ok = strings.CutSuffix(name, j.file.ext)
		if !ok {
			continue
		}
		day, suffix, numbered := strings.Cut(name, ".")
		if _, err := time.Parse(time.DateOnly, day); err != nil {
			continue
		}
		part := 0
		if numbered {
			part, err = strconv.Atoi(suffix)
			if err != nil || part <= 0 {
				continue
			}
		}
		list = append(list, segment{filepath.Join(dir, e.Name()), day, part})
	}
	sort.Slice(list, func(a, b int) bool {
		if list[a].day == list[b].day {
			return list[a].part > list[b].part
		}
		return list[a].day > list[b].day
	})
	return list, nil
}

// Recent visits complete JSON records newest first until accept returns false.
func (j *Journal) Recent(accept func(json.RawMessage) bool) error {
	segments, err := j.segments()
	if err != nil {
		return err
	}
	for _, s := range segments {
		more, err := readTail(s.path, accept)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || !more {
			return err
		}
	}
	return nil
}

func readTail(path string, accept func(json.RawMessage) bool) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	end, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return false, err
	}
	const block = 32 << 10
	var carry []byte
	skip := true // ignore an incomplete final line after a crash or concurrent write
	for end > 0 {
		n := min(int64(block), end)
		end -= n
		buf := make([]byte, n+int64(len(carry)))
		if _, err := f.ReadAt(buf[:n], end); err != nil {
			return false, err
		}
		copy(buf[n:], carry)
		for {
			idx := bytes.LastIndexByte(buf, '\n')
			if idx < 0 && end > 0 {
				break
			}
			line := buf[idx+1:]
			if !skip && json.Valid(line) && !accept(line) {
				return false, nil
			}
			skip = false
			if idx < 0 {
				return true, nil
			}
			buf = buf[:idx]
		}
		carry = buf
		if len(carry) > 128<<10 {
			carry = nil
			skip = true
		}
	}
	return true, nil
}
