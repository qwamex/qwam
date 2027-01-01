package project

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"
)

var slugRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CheckSlug(slug string) (bool, error) {
	slug = strings.TrimSpace(strings.ToLower(slug))
	if slug == "" || !slugRe.MatchString(slug) {
		return false, nil
	}
	exists, err := s.repo.SlugExists(slug)
	if err != nil {
		return false, err
	}
	return !exists, nil
}

func (s *Service) Create(ownerID int, name, description, projectType, visibility string) (*Project, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("name required")
	}
	projectType = strings.TrimSpace(projectType)
	if projectType == "" {
		projectType = "site"
	}
	visibility = strings.TrimSpace(visibility)
	if visibility != "public" && visibility != "private" {
		visibility = "private"
	}
	slug := slugify(name)
	if slug == "" {
		return nil, errors.New("invalid name")
	}
	exists, err := s.repo.SlugExists(slug)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("slug already taken")
	}
	var descPtr *string
	if d := strings.TrimSpace(description); d != "" {
		descPtr = &d
	}
	p := &Project{
		OwnerID:     ownerID,
		Name:        name,
		Slug:        slug,
		Description: descPtr,
		Type:        projectType,
		Visibility:  visibility,
	}
	return s.repo.Create(p)
}

func (s *Service) ListByOwner(ownerID int) ([]*Project, error) {
	return s.repo.ListByOwner(ownerID)
}

func (s *Service) GetBySlug(slug string) (*Project, error) {
	slug = strings.TrimSpace(strings.ToLower(slug))
	if slug == "" {
		return nil, errors.New("slug required")
	}
	return s.repo.FindBySlug(slug)
}

func (s *Service) GetState(ownerID int, slug string) (*Project, PluginsState, error) {
	p, err := s.repo.FindBySlug(slug)
	if err != nil {
		return nil, PluginsState{}, err
	}
	if p == nil || p.OwnerID != ownerID {
		return nil, PluginsState{}, errors.New("not found")
	}
	return p, ParsePluginsState(p.Context), nil
}

func (s *Service) GetPluginState(ownerID int, slug, pluginKey string) (*Project, PluginEntry, error) {
	p, state, err := s.GetState(ownerID, slug)
	if err != nil {
		return nil, PluginEntry{}, err
	}
	entry, ok := state.Plugins[pluginKey]
	if !ok {
		return p, PluginEntry{}, errors.New("plugin not found")
	}
	return p, entry, nil
}

func (s *Service) SavePluginBlob(ownerID int, slug, pluginKey string, blob json.RawMessage) (*Project, error) {
	p, state, err := s.GetState(ownerID, slug)
	if err != nil {
		return nil, err
	}
	entry, ok := state.Plugins[pluginKey]
	if !ok {
		return nil, errors.New("plugin not found")
	}
	entry.Blob = blob
	entry.Cache.BlobHash = HashBlob(blob)
	state.Plugins[pluginKey] = entry
	raw, err := state.Marshal()
	if err != nil {
		return nil, err
	}
	p.Context = json.RawMessage(raw)
	return s.repo.SaveContext(p.ID, raw)
}

func (s *Service) SetPluginCache(ownerID int, slug, pluginKey string, status PluginStatus, contextText string, blobHash string) (*Project, error) {
	p, state, err := s.GetState(ownerID, slug)
	if err != nil {
		return nil, err
	}
	entry, ok := state.Plugins[pluginKey]
	if !ok {
		return nil, errors.New("plugin not found")
	}
	entry.Cache.Status = status
	entry.Cache.Context = contextText
	if blobHash != "" {
		entry.Cache.BlobHash = blobHash
	}
	entry.Cache.ComputedAt = time.Now().UTC()
	state.Plugins[pluginKey] = entry
	raw, err := state.Marshal()
	if err != nil {
		return nil, err
	}
	p.Context = json.RawMessage(raw)
	return s.repo.SaveContext(p.ID, raw)
}

func (s *Service) InvalidateCache(ownerID int, slug, pluginKey string) (*Project, error) {
	p, state, err := s.GetState(ownerID, slug)
	if err != nil {
		return nil, err
	}
	entry, ok := state.Plugins[pluginKey]
	if !ok {
		return nil, errors.New("plugin not found")
	}
	entry.Cache.BlobHash = ""
	entry.Cache.ComputedAt = time.Time{}
	state.Plugins[pluginKey] = entry
	raw, err := state.Marshal()
	if err != nil {
		return nil, err
	}
	p.Context = json.RawMessage(raw)
	return s.repo.SaveContext(p.ID, raw)
}

func (s *Service) ResetPlugin(ownerID int, slug, pluginKey string) (*Project, error) {
	p, state, err := s.GetState(ownerID, slug)
	if err != nil {
		return nil, err
	}
	entry, ok := state.Plugins[pluginKey]
	if !ok {
		return nil, errors.New("plugin not found")
	}
	entry.Blob = json.RawMessage(`{}`)
	entry.Cache = PluginCache{
		Status:  PluginStatus{Missing: []string{}},
		Context: "",
	}
	state.Plugins[pluginKey] = entry
	raw, err := state.Marshal()
	if err != nil {
		return nil, err
	}
	p.Context = json.RawMessage(raw)
	return s.repo.SaveContext(p.ID, raw)
}

func (s *Service) EnsurePluginEntry(ownerID int, slug, pluginKey, pluginID, pluginVersion string) (*Project, error) {
	p, state, err := s.GetState(ownerID, slug)
	if err != nil {
		return nil, err
	}
	if _, ok := state.Plugins[pluginKey]; ok {
		return p, nil
	}
	state.Plugins[pluginKey] = PluginEntry{
		PluginID:      pluginID,
		PluginVersion: pluginVersion,
		Blob:          json.RawMessage(`{}`),
		Cache: PluginCache{
			Status:  PluginStatus{Missing: []string{}},
			Context: "",
		},
	}
	raw, err := state.Marshal()
	if err != nil {
		return nil, err
	}
	p.Context = json.RawMessage(raw)
	return s.repo.SaveContext(p.ID, raw)
}

func (s *Service) GetAllShared(ownerID int, slug string) (map[string]json.RawMessage, error) {
	_, state, err := s.GetState(ownerID, slug)
	if err != nil {
		return nil, err
	}
	if state.Shared == nil {
		return map[string]json.RawMessage{}, nil
	}
	return state.Shared, nil
}

func (s *Service) GetShared(ownerID int, slug, entity string) (json.RawMessage, error) {
	_, state, err := s.GetState(ownerID, slug)
	if err != nil {
		return nil, err
	}
	data, ok := state.Shared[entity]
	if !ok || len(data) == 0 {
		return json.RawMessage(`[]`), nil
	}
	return data, nil
}

func (s *Service) SetShared(ownerID int, slug, entity string, data json.RawMessage) error {
	p, state, err := s.GetState(ownerID, slug)
	if err != nil {
		return err
	}
	if state.Shared == nil {
		state.Shared = map[string]json.RawMessage{}
	}
	if len(data) == 0 {
		data = json.RawMessage(`[]`)
	}
	state.Shared[entity] = data
	raw, err := state.Marshal()
	if err != nil {
		return err
	}
	p.Context = json.RawMessage(raw)
	_, err = s.repo.SaveContext(p.ID, raw)
	return err
}

func HashBlob(blob json.RawMessage) string {
	sum := sha256.Sum256(blob)
	return "sha256:" + hex.EncodeToString(sum[:])
}
