package services

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"github.com/lc-Master/impresion-etiquetas/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	ListUsers(ctx context.Context) ([]domain.User, error)
	CreateUser(ctx context.Context, input domain.CreateUserInput) (*domain.User, error)
	UpdateUser(ctx context.Context, actorID, targetID domain.UUID, input domain.UpdateUserInput) (*domain.User, error)
	SetUserActive(ctx context.Context, actorID, targetID domain.UUID, isActive bool) (*domain.User, error)
}

type userService struct {
	users repository.UserRepository
}

func NewUserService(users repository.UserRepository) UserService {
	return &userService{users: users}
}

func isValidRole(role string) bool {
	return role == domain.RoleAdmin || role == domain.RoleOperator
}

func isValidEmail(value string) bool {
	addr, err := mail.ParseAddress(value)
	if err != nil || addr.Address != value {
		return false
	}
	parts := strings.Split(value, "@")
	return len(parts) == 2 && parts[0] != "" && strings.Contains(parts[1], ".")
}

func (s *userService) ListUsers(ctx context.Context) ([]domain.User, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return s.users.ListUsers(dbCtx)
}

func (s *userService) CreateUser(ctx context.Context, input domain.CreateUserInput) (*domain.User, error) {
	username := strings.ToLower(strings.TrimSpace(input.Username))
	fullName := strings.TrimSpace(input.FullName)
	role := strings.ToLower(strings.TrimSpace(input.Role))
	if !isValidEmail(username) || fullName == "" || input.Password == "" || !isValidRole(role) {
		return nil, fmt.Errorf("%w: revisa los datos del usuario", domain.ErrInvalidInput)
	}

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	existing, err := s.users.FindByUsername(dbCtx, username)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("%w: el correo electrónico ya está en uso", domain.ErrConflict)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	user := &domain.User{
		ID:           domain.NewUUID(),
		Username:     username,
		FullName:     fullName,
		PasswordHash: string(hash),
		Role:         role,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.users.CreateUser(dbCtx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userService) UpdateUser(ctx context.Context, actorID, targetID domain.UUID, input domain.UpdateUserInput) (*domain.User, error) {
	username := strings.ToLower(strings.TrimSpace(input.Username))
	fullName := strings.TrimSpace(input.FullName)
	role := strings.ToLower(strings.TrimSpace(input.Role))
	if targetID.IsZero() || !isValidEmail(username) || fullName == "" || !isValidRole(role) {
		return nil, fmt.Errorf("%w: revisa los datos del usuario", domain.ErrInvalidInput)
	}

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	target, err := s.users.FindByID(dbCtx, targetID)
	if err != nil {
		return nil, err
	}

	if !strings.EqualFold(target.Username, username) {
		existing, findErr := s.users.FindByUsername(dbCtx, username)
		if findErr != nil && !errors.Is(findErr, domain.ErrNotFound) {
			return nil, findErr
		}
		if existing != nil && existing.ID != target.ID {
			return nil, fmt.Errorf("%w: el correo electrónico ya está en uso", domain.ErrConflict)
		}
	}

	if target.IsActive && target.Role == domain.RoleAdmin && role != domain.RoleAdmin {
		adminCount, countErr := s.users.CountActiveAdmins(dbCtx)
		if countErr != nil {
			return nil, countErr
		}
		if adminCount <= 1 {
			return nil, fmt.Errorf("%w: debe existir al menos un administrador activo", domain.ErrConflict)
		}
	}

	var passwordHash string
	if input.Password != "" {
		hash, hashErr := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if hashErr != nil {
			return nil, hashErr
		}
		passwordHash = string(hash)
	}

	updated := &domain.User{
		ID:           target.ID,
		Username:     username,
		FullName:     fullName,
		Role:         role,
		PasswordHash: passwordHash,
		IsActive:     target.IsActive,
		CreatedAt:    target.CreatedAt,
		UpdatedAt:    time.Now().UTC(),
	}
	if err := s.users.UpdateUser(dbCtx, updated); err != nil {
		return nil, err
	}
	return s.users.FindByID(dbCtx, target.ID)
}

func (s *userService) SetUserActive(ctx context.Context, actorID, targetID domain.UUID, isActive bool) (*domain.User, error) {
	if targetID.IsZero() {
		return nil, fmt.Errorf("%w: identificador de usuario inválido", domain.ErrInvalidInput)
	}
	if !isActive && actorID == targetID {
		return nil, fmt.Errorf("%w: no puedes inhabilitar tu propio usuario", domain.ErrConflict)
	}

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	target, err := s.users.FindByID(dbCtx, targetID)
	if err != nil {
		return nil, err
	}

	if !isActive && target.IsActive && target.Role == domain.RoleAdmin {
		adminCount, countErr := s.users.CountActiveAdmins(dbCtx)
		if countErr != nil {
			return nil, countErr
		}
		if adminCount <= 1 {
			return nil, fmt.Errorf("%w: debe existir al menos un administrador activo", domain.ErrConflict)
		}
	}

	if err := s.users.SetUserActive(dbCtx, target.ID, isActive); err != nil {
		return nil, err
	}
	return s.users.FindByID(dbCtx, target.ID)
}
