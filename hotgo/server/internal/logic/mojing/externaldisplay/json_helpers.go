package externaldisplay

import (
	"encoding/json"
	"strconv"
	"strings"
)

func nestedPayload(raw map[string]interface{}, keys ...string) map[string]interface{} {
	for _, key := range keys {
		if nested, ok := raw[key].(map[string]interface{}); ok {
			return nested
		}
	}
	return raw
}

func firstString(raw map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		value := lookup(raw, key)
		switch v := value.(type) {
		case string:
			if strings.TrimSpace(v) != "" {
				return strings.TrimSpace(v)
			}
		case json.Number:
			return v.String()
		case float64:
			return strconv.FormatFloat(v, 'f', -1, 64)
		case int:
			return strconv.Itoa(v)
		case int64:
			return strconv.FormatInt(v, 10)
		}
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func firstInt(raw map[string]interface{}, keys ...string) int {
	for _, key := range keys {
		value := lookup(raw, key)
		switch v := value.(type) {
		case int:
			return v
		case int64:
			return int(v)
		case float64:
			return int(v)
		case json.Number:
			if n, err := v.Int64(); err == nil {
				return int(n)
			}
		case string:
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				return n
			}
		}
	}
	return 0
}

func firstBool(raw map[string]interface{}, keys ...string) bool {
	for _, key := range keys {
		value := lookup(raw, key)
		switch v := value.(type) {
		case bool:
			return v
		case string:
			text := strings.TrimSpace(strings.ToLower(v))
			return text == "true" || text == "1" || text == "yes"
		case json.Number:
			n, _ := v.Int64()
			return n != 0
		case float64:
			return v != 0
		}
	}
	return false
}

func firstMap(raw map[string]interface{}, keys ...string) map[string]interface{} {
	for _, key := range keys {
		value := lookup(raw, key)
		switch v := value.(type) {
		case map[string]interface{}:
			return v
		case string:
			var decoded map[string]interface{}
			if json.Unmarshal([]byte(v), &decoded) == nil {
				return decoded
			}
		}
	}
	return map[string]interface{}{}
}

func mapList(items []interface{}) []map[string]interface{} {
	if len(items) == 0 {
		return []map[string]interface{}{}
	}
	out := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		if record, ok := item.(map[string]interface{}); ok {
			out = append(out, record)
		}
	}
	return out
}

func firstArray(raw map[string]interface{}, keys ...string) []interface{} {
	for _, key := range keys {
		switch value := lookup(raw, key).(type) {
		case []interface{}:
			return value
		}
	}
	return nil
}

func firstStringSlice(raw map[string]interface{}, keys ...string) []string {
	for _, key := range keys {
		switch value := lookup(raw, key).(type) {
		case []interface{}:
			out := make([]string, 0, len(value))
			for _, item := range value {
				if text := strings.TrimSpace(firstString(map[string]interface{}{"value": item}, "value")); text != "" {
					out = append(out, text)
				}
			}
			return out
		case []string:
			return append([]string(nil), value...)
		case string:
			var decoded []string
			if json.Unmarshal([]byte(value), &decoded) == nil {
				return decoded
			}
			if strings.TrimSpace(value) != "" {
				return []string{strings.TrimSpace(value)}
			}
		}
	}
	return nil
}

func lookup(raw map[string]interface{}, key string) interface{} {
	current := interface{}(raw)
	for _, part := range strings.Split(key, ".") {
		obj, ok := current.(map[string]interface{})
		if !ok {
			return nil
		}
		current = obj[part]
	}
	return current
}
