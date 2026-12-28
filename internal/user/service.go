package user

import (
	"crypto/rand"
	"encoding/hex"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Register(username, password string) error {
	if username == "" || len(password) < 6 {
		return errors.New("username required and password min 6 chars")
	}
	existing, err := s.repo.FindByUsername(username)
	if err != nil {
		return err
	}
	if existing != nil {
		return errors.New("username already taken")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = s.repo.Create(username, string(hash))
	return err
}

func (s *Service) Login(username, password string) (string, error) {
	u, err := s.repo.FindByUsername(username)
	if err != nil {
		return "", err
	}
	if u == nil {
		return "", errors.New("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}
	token := generateToken()
	if err := s.repo.UpdateSessionToken(u.ID, token); err != nil {
		return "", err
	}
	return token, nil
}

func (s *Service) Logout(token string) error {
	return s.repo.ClearSessionToken(token)
}

func generateToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
