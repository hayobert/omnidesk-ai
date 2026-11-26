package model

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
)

// StringArray is a PostgreSQL text[] value that also serializes as a JSON array.
// It avoids passing a Go []string as a scalar SQL parameter through GORM.
type StringArray []string

// Value implements driver.Valuer using PostgreSQL array-literal escaping.
func (a StringArray) Value() (driver.Value, error) {
	if a == nil {
		return "{}", nil
	}
	var b strings.Builder
	b.WriteByte('{')
	for i, value := range a {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('"')
		for _, r := range value {
			if r == '\\' || r == '"' {
				b.WriteByte('\\')
			}
			b.WriteRune(r)
		}
		b.WriteByte('"')
	}
	b.WriteByte('}')
	return b.String(), nil
}

// Scan implements sql.Scanner for PostgreSQL text[] values.
func (a *StringArray) Scan(src any) error {
	if a == nil {
		return errors.New("model.StringArray: Scan on nil receiver")
	}
	if src == nil {
		*a = nil
		return nil
	}
	var raw string
	switch value := src.(type) {
	case string:
		raw = value
	case []byte:
		raw = string(value)
	default:
		return fmt.Errorf("model.StringArray: cannot scan %T", src)
	}
	parsed, err := parsePostgresTextArray(raw)
	if err != nil {
		return err
	}
	*a = StringArray(parsed)
	return nil
}

func parsePostgresTextArray(raw string) ([]string, error) {
	if len(raw) < 2 || raw[0] != '{' || raw[len(raw)-1] != '}' {
		return nil, fmt.Errorf("model.StringArray: invalid PostgreSQL array %q", raw)
	}
	body := raw[1 : len(raw)-1]
	if body == "" {
		return []string{}, nil
	}
	result := make([]string, 0)
	for i := 0; i < len(body); {
		var item strings.Builder
		quoted := body[i] == '"'
		if quoted {
			i++
		}
		closed := !quoted
		for i < len(body) {
			c := body[i]
			if c == '\\' {
				i++
				if i >= len(body) {
					return nil, errors.New("model.StringArray: dangling escape in PostgreSQL array")
				}
				item.WriteByte(body[i])
				i++
				continue
			}
			if quoted && c == '"' {
				i++
				closed = true
				break
			}
			if !quoted && c == ',' {
				break
			}
			item.WriteByte(c)
			i++
		}
		if !closed {
			return nil, errors.New("model.StringArray: unterminated quoted value in PostgreSQL array")
		}
		result = append(result, item.String())
		if i < len(body) {
			if body[i] != ',' {
				return nil, errors.New("model.StringArray: invalid delimiter in PostgreSQL array")
			}
			i++
			if i == len(body) {
				return nil, errors.New("model.StringArray: trailing delimiter in PostgreSQL array")
			}
		}
	}
	return result, nil
}
