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
	Plugins map[string]PluginEntry `json:"plugins"`
}

func ParsePluginsState(raw json.RawMessage) PluginsState {
	state := PluginsState{Plugins: map[string]PluginEntry{}}
	if len(raw) == 0 {
		return state
	}
	var parsed PluginsState
	if err := json.Unmarshal(raw, &parsed); err != nil || parsed.Plugins == nil {
		return state
	}
	return parsed
}

func (s PluginsState) Marshal() ([]byte, error) {
	if s.Plugins == nil {
		s.Plugins = map[string]PluginEntry{}
	}
	return json.Marshal(s)
}
