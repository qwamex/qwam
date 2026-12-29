package project

import (
	"database/sql"
	"encoding/json"
	"errors"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) SlugExists(slug string) (bool, error) {
	var exists int
	err := r.db.QueryRow(`SELECT 1 FROM projects WHERE slug = ? LIMIT 1`, slug).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *Repository) Create(p *Project) (*Project, error) {
	res, err := r.db.Exec(
		`INSERT INTO projects (owner_id, name, slug, description, type, visibility)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		p.OwnerID, p.Name, p.Slug, p.Description, p.Type, p.Visibility,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	p.ID = id

	row := r.db.QueryRow(
		`SELECT id, owner_id, name, slug, description, type, status, visibility, avatar_url, context, created_at, updated_at
 			FROM projects WHERE id = ?`, id,
	)
	return scanProject(row)
}

func (r *Repository) ListByOwner(ownerID int) ([]*Project, error) {
	rows, err := r.db.Query(
		`SELECT id, owner_id, name, slug, description, type, status, visibility, avatar_url, context, created_at, updated_at
 			FROM projects WHERE owner_id = ? ORDER BY created_at DESC`, ownerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []*Project
	for rows.Next() {
		p, err := scanProjectRows(rows)
		if err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

func scanProject(row *sql.Row) (*Project, error) {
	var p Project
	var desc, status, avatar, ctx sql.NullString
	err := row.Scan(&p.ID, &p.OwnerID, &p.Name, &p.Slug, &desc, &p.Type, &status, &p.Visibility, &avatar, &ctx, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if desc.Valid {
		p.Description = &desc.String
	}
	if status.Valid {
		p.Status = &status.String
	}
	if avatar.Valid {
		p.AvatarURL = &avatar.String
	}
	if ctx.Valid {
		p.Context = json.RawMessage(ctx.String)
	}
	return &p, nil
}

func scanProjectRows(rows *sql.Rows) (*Project, error) {
	var p Project
	var desc, status, avatar, ctx sql.NullString
	err := rows.Scan(&p.ID, &p.OwnerID, &p.Name, &p.Slug, &desc, &p.Type, &status, &p.Visibility, &avatar, &ctx, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if desc.Valid {
		p.Description = &desc.String
	}
	if status.Valid {
		p.Status = &status.String
	}
	if avatar.Valid {
		p.AvatarURL = &avatar.String
	}
	if ctx.Valid {
		p.Context = json.RawMessage(ctx.String)
	}
	return &p, nil
}

func (r *Repository) FindBySlug(slug string) (*Project, error) {
	row := r.db.QueryRow(
		`SELECT id, owner_id, name, slug, description, type, status, visibility, avatar_url, context, created_at, updated_at
		 FROM projects WHERE slug = ?`, slug,
	)
	return scanProject(row)
}

func (r *Repository) SaveContext(id int64, raw []byte) (*Project, error) {
	_, err := r.db.Exec(`UPDATE projects SET context = ? WHERE id = ?`, string(raw), id)
	if err != nil {
		return nil, err
	}
	row := r.db.QueryRow(
		`SELECT id, owner_id, name, slug, description, type, status, visibility, avatar_url, context, created_at, updated_at
		 FROM projects WHERE id = ?`, id,
	)
	return scanProject(row)
}
