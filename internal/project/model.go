package project

import (
	"encoding/json"
	"time"
)

type Project struct {
	ID          int64           `json:"id"`
	OwnerID     int             `json:"owner_id"`
	Name        string          `json:"name"`
	Slug        string          `json:"slug"`
	Description *string         `json:"description"`
	Type        string          `json:"type"`
	Status      *string         `json:"status"`
	Visibility  string          `json:"visibility"`
	AvatarURL   *string         `json:"avatar_url"`
	Context     json.RawMessage `json:"context,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type PluginStatus struct {
	Valid   bool     `json:"valid"`
	Filled  int      `json:"filled"`
	Total   int      `json:"total"`
	Missing []string `json:"missing"`
}

type PluginCache struct {
	Status     PluginStatus `json:"status"`
	Context    string       `json:"context"`
	BlobHash   string       `json:"blobHash"`
	ComputedAt time.Time    `json:"computedAt"`
}

type PluginEntry struct {
	PluginID      string          `json:"pluginId"`
	PluginVersion string          `json:"pluginVersion"`
	Blob          json.RawMessage `json:"blob"`
	Cache         PluginCache     `json:"cache"`
}

type PluginsState struct {
	Shared  map[string]json.RawMessage `json:"shared,omitempty"`
	Plugins map[string]PluginEntry     `json:"plugins"`
}

func ParsePluginsState(raw json.RawMessage) PluginsState {
	state := PluginsState{
		Shared:  map[string]json.RawMessage{},
		Plugins: map[string]PluginEntry{},
	}
	if len(raw) == 0 {
		return state
	}
	var parsed PluginsState
	if err := json.Unmarshal(raw, &parsed); err != nil || parsed.Plugins == nil {
		return state
	}
	if parsed.Shared == nil {
		parsed.Shared = map[string]json.RawMessage{}
	}
	return parsed
}

func (s PluginsState) Marshal() ([]byte, error) {
	if s.Plugins == nil {
		s.Plugins = map[string]PluginEntry{}
	}
	if s.Shared == nil {
		s.Shared = map[string]json.RawMessage{}
	}
	return json.Marshal(s)
}

type PluginInitPayload struct {
	Type          string                     `json:"type"`
	RequestID     string                     `json:"requestId"`
	PluginKey     string                     `json:"pluginKey"`
	PluginID      string                     `json:"pluginId"`
	PluginVersion string                     `json:"pluginVersion"`
	Blob          json.RawMessage            `json:"blob"`
	Shared        map[string]json.RawMessage `json:"shared,omitempty"`
	Theme         ThemePayload               `json:"theme"`
	Locale        string                     `json:"locale"`
	Capabilities  []string                   `json:"capabilities"`
	Manifest      json.RawMessage            `json:"manifest,omitempty"`
}

type ThemePayload struct {
	Bg         string `json:"bg"`
	Fg         string `json:"fg"`
	Radius     string `json:"radius"`
	FontFamily string `json:"fontFamily"`
	Mode       string `json:"mode"`
}

func DefaultTheme() ThemePayload {
	return ThemePayload{
		Bg:         "#F3E4EC",
		Fg:         "#0D1E4C",
		Radius:     "14px",
		FontFamily: "Inter, system-ui, -apple-system, Segoe UI, sans-serif",
		Mode:       "light",
	}
}
