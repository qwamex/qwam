package user

import (
	"database/sql"
	"errors"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(username, passwordHash string) (*User, error) {
	res, err := r.db.Exec(
		`INSERT INTO users (username, password_hash, role) VALUES (?, ?, 'user')`,
		username, passwordHash,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &User{ID: int(id), Username: username, Role: "user"}, nil
}

func (r *Repository) FindByUsername(username string) (*User, error) {
	row := r.db.QueryRow(
		`SELECT id, username, password_hash, session_token, role, created_at
		 FROM users WHERE username = ?`, username,
	)
	return scanUser(row)
}

func (r *Repository) FindBySessionToken(token string) (*User, error) {
	row := r.db.QueryRow(
		`SELECT id, username, password_hash, session_token, role, created_at
		 FROM users WHERE session_token = ?`, token,
	)
	return scanUser(row)
}

func (r *Repository) UpdateSessionToken(userID int, token string) error {
	_, err := r.db.Exec(`UPDATE users SET session_token = ? WHERE id = ?`, token, userID)
	return err
}

func (r *Repository) ClearSessionToken(token string) error {
	_, err := r.db.Exec(`UPDATE users SET session_token = NULL WHERE session_token = ?`, token)
	return err
}

func scanUser(row *sql.Row) (*User, error) {
	var u User
	var token sql.NullString
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &token, &u.Role, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if token.Valid {
		u.SessionToken = &token.String
	}
	return &u, nil
}
