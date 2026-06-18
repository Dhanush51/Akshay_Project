// Package service holds the application's business logic. It depends only on
// the domain ports, never on GORM, Gin, or any concrete infrastructure.
package service

import (
	"context"
	"fmt"
	"net/mail"
	"strings"

	"github.com/akshay/obe-backend/internal/domain"
	"github.com/akshay/obe-backend/internal/security"
)

// AuthService handles registration and login.
type AuthService struct {
	users  domain.UserRepository
	tokens *security.TokenManager
}

// NewAuthService builds an AuthService.
func NewAuthService(users domain.UserRepository, tokens *security.TokenManager) *AuthService {
	return &AuthService{users: users, tokens: tokens}
}

// Register creates a new teacher account.
func (s *AuthService) Register(ctx context.Context, name, email, password string) (*domain.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	name = strings.TrimSpace(name)

	if _, err := mail.ParseAddress(email); err != nil {
		return nil, fmt.Errorf("%w: a valid email address is required", domain.ErrValidation)
	}
	if name == "" {
		return nil, fmt.Errorf("%w: name is required", domain.ErrValidation)
	}
	if !security.IsStrongPassword(password) {
		return nil, fmt.Errorf("%w: password must be at least 8 characters and include a letter and a number", domain.ErrValidation)
	}

	if existing, err := s.users.FindByEmail(ctx, email); err == nil && existing != nil {
		return nil, domain.ErrConflict
	}

	hash, err := security.HashPassword(password)
	if err != nil {
		return nil, err
	}
	u := &domain.User{Name: name, Email: email, PasswordHash: hash, Role: domain.RoleTeacher}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// Login verifies credentials and returns a signed token plus the user.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, *domain.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	u, err := s.users.FindByEmail(ctx, email)
	if err != nil || u == nil || !security.CheckPassword(u.PasswordHash, password) {
		return "", nil, domain.ErrUnauthorized
	}
	token, err := s.tokens.Generate(u.ID, u.Email, u.Role)
	if err != nil {
		return "", nil, err
	}
	return token, u, nil
}
