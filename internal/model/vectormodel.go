package model

import (
	"database/sql/driver"
	"fmt"
	"strconv"
	"strings"
)

// Vector is a lightweight pgvector representation. It keeps the model package
// independent from a provider-specific vector client.
type Vector []float32

func (v Vector) Value() (driver.Value, error) {
	parts := make([]string, len(v))
	for i, n := range v {
		parts[i] = strconv.FormatFloat(float64(n), 'g', -1, 32)
	}
	return "[" + strings.Join(parts, ",") + "]", nil
}

func (v *Vector) Scan(src any) error {
	if src == nil {
		*v = nil
		return nil
	}
	var raw string
	switch x := src.(type) {
	case string:
		raw = x
	case []byte:
		raw = string(x)
	default:
		return fmt.Errorf("cannot scan pgvector from %T", src)
	}
	raw = strings.TrimSpace(strings.Trim(raw, "[]"))
	if raw == "" {
		*v = Vector{}
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make(Vector, len(parts))
	for i, part := range parts {
		n, err := strconv.ParseFloat(strings.TrimSpace(part), 32)
		if err != nil {
			return err
		}
		out[i] = float32(n)
	}
	*v = out
	return nil
}
