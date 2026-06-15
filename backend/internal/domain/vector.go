package domain

import (
	"database/sql/driver"
	"fmt"
	"strconv"
	"strings"
)

// Vector stores pgvector-compatible float values without leaking SQL details
// into retrieval and ingestion services.
type Vector []float32

func (v Vector) Value() (driver.Value, error) {
	if len(v) == 0 {
		return nil, nil
	}

	parts := make([]string, len(v))
	for i, value := range v {
		parts[i] = strconv.FormatFloat(float64(value), 'f', -1, 32)
	}

	return "[" + strings.Join(parts, ",") + "]", nil
}

func (v *Vector) Scan(value any) error {
	if value == nil {
		*v = nil
		return nil
	}

	var raw string
	switch typed := value.(type) {
	case string:
		raw = typed
	case []byte:
		raw = string(typed)
	default:
		return fmt.Errorf("scan vector: unsupported value type %T", value)
	}

	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "[")
	raw = strings.TrimSuffix(raw, "]")
	if raw == "" {
		*v = Vector{}
		return nil
	}

	parts := strings.Split(raw, ",")
	values := make(Vector, len(parts))
	for i, part := range parts {
		parsed, err := strconv.ParseFloat(strings.TrimSpace(part), 32)
		if err != nil {
			return fmt.Errorf("scan vector item %d: %w", i, err)
		}
		values[i] = float32(parsed)
	}

	*v = values
	return nil
}
