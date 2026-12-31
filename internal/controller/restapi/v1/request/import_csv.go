package request

import (
	"encoding/csv"
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

var errInvalidCSV = errors.New("invalid import CSV")

// ReadImportCSV 接受 UTF-8（含 BOM），行号只计算表头后的数据记录。
func ReadImportCSV(r io.Reader) ([]map[string]string, error) {
	reader := csv.NewReader(r)
	names, err := reader.Read()
	if err != nil {
		return nil, err
	}
	if len(names) > 4 {
		return nil, errInvalidCSV
	}
	names[0] = strings.TrimPrefix(names[0], "\ufeff")
	seen := map[string]bool{}
	for _, key := range names {
		if strings.TrimSpace(key) == "" || !utf8.ValidString(key) || seen[key] {
			return nil, errInvalidCSV
		}
		seen[key] = true
	}
	var rows []map[string]string
	for {
		values, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		if err != nil {
			return nil, err
		}
		if len(rows) >= 20000 {
			return nil, errInvalidCSV
		}
		row := make(map[string]string, len(names))
		for i, value := range values {
			if !utf8.ValidString(value) {
				return nil, errInvalidCSV
			}
			row[names[i]] = value
		}
		rows = append(rows, row)
	}
}
