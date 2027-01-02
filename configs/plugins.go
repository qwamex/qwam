package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
)

type PluginManifest struct {
	ID          string          `json:"id"`
	Type        string          `json:"type"`
	Author      string          `json:"author"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Version     string          `json:"version"`
	Entry       string          `json:"entry,omitempty"`
	UI          PluginUIConfig  `json:"ui,omitempty"`
	DataSchema  json.RawMessage `json:"dataSchema,omitempty"`
	Fields      json.RawMessage `json:"fields,omitempty"`
	Extract     json.RawMessage `json:"extract,omitempty"`
}

type PluginUIConfig struct {
	Mode            string `json:"mode,omitempty"`
	Title           string `json:"title,omitempty"`
	CardDescription string `json:"cardDescription,omitempty"`
	Placement       string `json:"placement,omitempty"`
	PlaceName       string `json:"placeName,omitempty"`
}

type SiteManifest struct {
	Name     string            `json:"name"`
	Version  string            `json:"version"`
	Plugins  map[string]string `json:"plugins"`
	Entities map[string]string `json:"entities"`
}

type PluginRegistry struct {
	Manifests map[string]*PluginManifest
	Order     []string
	BaseDir   string
}

const siteManifestPath = "entities/site/manifest.json"

func LoadSiteManifest() (*SiteManifest, error) {
	data, err := os.ReadFile(siteManifestPath)
	if err != nil {
		return nil, err
	}
	var m SiteManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	if m.Plugins == nil {
		m.Plugins = map[string]string{}
	}
	if m.Entities == nil {
		m.Entities = map[string]string{}
	}
	return &m, nil
}

func LoadPluginRegistry() (*PluginRegistry, error) {
	sm, err := LoadSiteManifest()
	if err != nil {
		return nil, err
	}

	baseDir := filepath.Dir(siteManifestPath)
	reg := &PluginRegistry{
		Manifests: map[string]*PluginManifest{},
		BaseDir:   baseDir,
	}

	keys := make([]string, 0, len(sm.Plugins))
	for k := range sm.Plugins {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		rel := sm.Plugins[k]
		full := filepath.Join(baseDir, rel)
		data, err := os.ReadFile(full)
		if err != nil {
			return nil, err
		}
		var m PluginManifest
		if err := json.Unmarshal(data, &m); err != nil {
			return nil, err
		}
		reg.Manifests[k] = &m
		reg.Order = append(reg.Order, k)
	}
	return reg, nil
}

func (r *PluginRegistry) Settings() []*PluginManifest {
	out := make([]*PluginManifest, 0, len(r.Order))
	for _, k := range r.Order {
		m := r.Manifests[k]
		if m != nil && m.Type == "setting" {
			out = append(out, m)
		}
	}
	return out
}

func (r *PluginRegistry) EntryURL(key string) string {
	m := r.Manifests[key]
	if m == nil || m.Entry == "" {
		return ""
	}
	return "/plugin-assets/" + key + "/" + m.Entry
}

func (r *PluginRegistry) KeyByID(pluginID string) (string, *PluginManifest, bool) {
	for k, m := range r.Manifests {
		if m != nil && m.ID == pluginID {
			return k, m, true
		}
	}
	return "", nil, false
}
