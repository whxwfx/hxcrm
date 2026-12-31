package entity

import (
	"database/sql/driver"
	"fmt"
	"strings"
)

// TextArray 映射 PostgreSQL text[]。nil 写入 NULL，空切片写入 {}。
type TextArray []string

func (TextArray) GormDataType() string { return "text[]" }

func (a TextArray) Value() (driver.Value, error) {
	if a == nil {
		return nil, nil
	}
	var b strings.Builder
	b.WriteByte('{')
	for i, s := range a {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('"')
		for j := 0; j < len(s); j++ {
			if s[j] == '"' || s[j] == '\\' {
				b.WriteByte('\\')
			}
			b.WriteByte(s[j])
		}
		b.WriteByte('"')
	}
	b.WriteByte('}')
	return b.String(), nil
}

func (a *TextArray) Scan(src any) error {
	if a == nil {
		return fmt.Errorf("entity: TextArray scan on nil pointer")
	}
	switch v := src.(type) {
	case nil:
		*a = nil
		return nil
	case string:
		parsed, err := parseTextArray(v)
		if err != nil {
			return err
		}
		*a = parsed
		return nil
	case []byte:
		parsed, err := parseTextArray(string(v))
		if err != nil {
			return err
		}
		*a = parsed
		return nil
	case []string:
		*a = append(TextArray(nil), v...)
		return nil
	default:
		return fmt.Errorf("entity: cannot scan %T into TextArray", src)
	}
}

func parseTextArray(s string) (TextArray, error) {
	if len(s) < 2 || s[0] != '{' || s[len(s)-1] != '}' {
		return nil, fmt.Errorf("entity: invalid text array %q", s)
	}
	body := s[1 : len(s)-1]
	if body == "" {
		return TextArray{}, nil
	}
	var out TextArray
	for i := 0; i < len(body); {
		if body[i] == '"' {
			var elem strings.Builder
			i++
			closed := false
			for i < len(body) {
				c := body[i]
				if c == '\\' {
					if i+1 >= len(body) {
						return nil, fmt.Errorf("entity: truncated text array escape")
					}
					elem.WriteByte(body[i+1])
					i += 2
					continue
				}
				if c == '"' {
					i++
					closed = true
					break
				}
				elem.WriteByte(c)
				i++
			}
			if !closed {
				return nil, fmt.Errorf("entity: unclosed text array element")
			}
			out = append(out, elem.String())
		} else {
			j := i
			for j < len(body) && body[j] != ',' {
				j++
			}
			raw := body[i:j]
			if raw == "NULL" {
				return nil, fmt.Errorf("entity: text array null element")
			}
			out = append(out, raw)
			i = j
		}
		if i == len(body) {
			break
		}
		if body[i] != ',' {
			return nil, fmt.Errorf("entity: invalid text array %q", s)
		}
		i++
		if i == len(body) {
			return nil, fmt.Errorf("entity: trailing comma in text array")
		}
	}
	return out, nil
}
