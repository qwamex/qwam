package project

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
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

func (s *Service) UpdateSectionField(ownerID int, slug, section, field, value string) (*Project, error) {
	p, err := s.repo.FindBySlug(slug)
	if err != nil {
		return nil, err
	}
	if p == nil || p.OwnerID != ownerID {
		return nil, errors.New("not found")
	}
	ctx := ParseContext(p.Context)
	SetFieldContext(ctx, section, field, value)
	raw, err := json.Marshal(ctx)
	if err != nil {
		return nil, err
	}
	p.Context = json.RawMessage(raw)
	return s.repo.SaveContext(p.ID, raw)
}
