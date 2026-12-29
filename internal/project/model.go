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
