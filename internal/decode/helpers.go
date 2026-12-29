package decode

import (
	"encoding/json"
	"fmt"
)

func unmarshalNested(raw json.RawMessage) ([]any, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var arr []any
	if err := json.Unmarshal(raw, &arr); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}
	return arr, nil
}

func at(arr []any, idx int) any {
	if idx < 0 || idx >= len(arr) {
		return nil
	}
	return arr[idx]
}

func atSlice(arr []any, idx int) []any {
	v := at(arr, idx)
	if v == nil {
		return nil
	}
	if s, ok := v.([]any); ok {
		return s
	}
	return nil
}

// atFloat returns the number at idx, or 0 when it is missing or not a number.
// unmarshalNested decodes every JSON number as float64, so no other numeric
// type can occur.
func atFloat(arr []any, idx int) float64 {
	if n, ok := at(arr, idx).(float64); ok {
		return n
	}
	return 0
}

// atInt64 returns the number at idx truncated to int64, or 0 when it is
// missing or not a number.
func atInt64(arr []any, idx int) int64 {
	if n, ok := at(arr, idx).(float64); ok {
		return int64(n)
	}
	return 0
}

func atString(arr []any, idx int) string {
	v := at(arr, idx)
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}
