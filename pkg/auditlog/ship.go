package auditlog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// ShipRecord is the PII-minimal line stored in the write-once log: pseudonymous ids, type, result, time.
// No IPs, no metadata.
type ShipRecord struct {
	ID       string `json:"id"`
	TsMicro  int64  `json:"ts"`
	Category string `json:"category"`
	Type     string `json:"type"`
	Result   string `json:"result"`
	User     string `json:"user,omitempty"`
	Actor    string `json:"actor,omitempty"`
}

func WindowKey(prefix, category string, start time.Time) string {
	return fmt.Sprintf("%s/%s/%s.ndjson", prefix, category, start.UTC().Format("2006/01/02/15"))
}

// ParseWindowKey recovers (category, window start) from an object key such as events/auth/2026/11/23/14.ndjson.
func ParseWindowKey(key string) (category string, start time.Time, ok bool) {
	parts := strings.Split(strings.TrimSuffix(key, ".ndjson"), "/")
	if len(parts) != 6 {
		return "", time.Time{}, false
	}
	t, err := time.Parse("2006/01/02/15", strings.Join(parts[2:], "/"))
	if err != nil {
		return "", time.Time{}, false
	}
	return parts[1], t.UTC(), true
}

func Encode(records []ShipRecord) []byte {
	var buf bytes.Buffer
	for _, r := range records {
		b, _ := json.Marshal(r)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return buf.Bytes()
}

func Decode(data []byte) ([]ShipRecord, error) {
	var out []ShipRecord
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var r ShipRecord
		if err := json.Unmarshal(line, &r); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}
