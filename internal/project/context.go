package project

import (
	"encoding/json"
)

func ParseContext(raw json.RawMessage) map[string]map[string]any {
	if len(raw) == 0 {
		return map[string]map[string]any{}
	}
	var out map[string]map[string]any
	if err := json.Unmarshal(raw, &out); err != nil || out == nil {
		return map[string]map[string]any{}
	}
	return out
}

func GetFieldContext(ctx map[string]map[string]any, section, field string) string {
	sec, ok := ctx[section]
	if !ok {
		return ""
	}
	fields, ok := sec["fields"].(map[string]any)
	if !ok {
		return ""
	}
	f, ok := fields[field].(map[string]any)
	if !ok {
		return ""
	}
	v, _ := f["context"].(string)
	return v
}

func SetFieldContext(ctx map[string]map[string]any, section, field, value string) {
	sec, ok := ctx[section]
	if !ok {
		sec = map[string]any{}
		ctx[section] = sec
	}
	fields, ok := sec["fields"].(map[string]any)
	if !ok {
		fields = map[string]any{}
		sec["fields"] = fields
	}
	f, ok := fields[field].(map[string]any)
	if !ok {
		f = map[string]any{}
		fields[field] = f
	}
	f["context"] = value
}
