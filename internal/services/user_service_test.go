package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/lc-Master/impresion-etiquetas/internal/config"
	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type fakeUserRepo struct {
	users map[domain.UUID]*domain.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{users: make(map[domain.UUID]*domain.User)}
}

func (r *fakeUserRepo) CountUsers(ctx context.Context) (int, error) {
	return len(r.users), nil
}

func (r *fakeUserRepo) CountActiveAdmins(ctx context.Context) (int, error) {
	count := 0
	for _, u := range r.users {
		if u.IsActive && u.Role == domain.RoleAdmin {
			count++
		}
	}
	return count, nil
}

func (r *fakeUserRepo) ListUsers(ctx context.Context) ([]domain.User, error) {
	out := make([]domain.User, 0, len(r.users))
	for _, u := range r.users {
		out = append(out, *u)
	}
	return out, nil
}

func (r *fakeUserRepo) CreateUser(ctx context.Context, user *domain.User) error {
	cp := *user
	if cp.ID.IsZero() {
		cp.ID = domain.NewUUID()
	}
	r.users[cp.ID] = &cp
	return nil
}

func (r *fakeUserRepo) FindByID(ctx context.Context, id domain.UUID) (*domain.User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (r *fakeUserRepo) FindByUsername(ctx context.Context, username string) (*domain.User, error) {
	for _, u := range r.users {
		if strings.EqualFold(u.Username, username) {
			cp := *u
			return &cp, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *fakeUserRepo) FindActiveByUsername(ctx context.Context, username string) (*domain.User, error) {
	for _, u := range r.users {
		if u.IsActive && strings.EqualFold(u.Username, username) {
			cp := *u
			return &cp, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *fakeUserRepo) FindActiveByID(ctx context.Context, id domain.UUID) (*domain.User, error) {
	u, ok := r.users[id]
	if !ok || !u.IsActive {
		return nil, domain.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (r *fakeUserRepo) UpdateUser(ctx context.Context, user *domain.User) error {
	existing, ok := r.users[user.ID]
	if !ok {
		return domain.ErrNotFound
	}
	existing.Username = user.Username
	existing.FullName = user.FullName
	existing.Role = user.Role
	existing.UpdatedAt = time.Now().UTC()
	if user.PasswordHash != "" {
		existing.PasswordHash = user.PasswordHash
	}
	return nil
}

func (r *fakeUserRepo) SetUserActive(ctx context.Context, userID domain.UUID, isActive bool) error {
	existing, ok := r.users[userID]
	if !ok {
		return domain.ErrNotFound
	}
	existing.IsActive = isActive
	existing.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *fakeUserRepo) UpdatePasswordHash(ctx context.Context, userID domain.UUID, passwordHash string) error {
	existing, ok := r.users[userID]
	if !ok || !existing.IsActive {
		return domain.ErrNotFound
	}
	existing.PasswordHash = passwordHash
	return nil
}

func (r *fakeUserRepo) CountSecurityQuestions(ctx context.Context, userID domain.UUID) (int, error) {
	return 0, nil
}

func (r *fakeUserRepo) ListSecurityQuestions(ctx context.Context, userID domain.UUID) ([]domain.UserSecurityQuestion, error) {
	return nil, nil
}

func (r *fakeUserRepo) ReplaceSecurityQuestions(ctx context.Context, userID domain.UUID, questions []domain.UserSecurityQuestion) error {
	return nil
}

func TestUserServiceLifecycleAndSafeguards(t *testing.T) {
	ctx := context.Background()
	repo := newFakeUserRepo()
	authSvc := NewAuthService(repo, config.JwtConfig{Secret: "test-secret", AccessExpiryMinutes: 60})
	userSvc := NewUserService(repo)

	firstLogin, err := authSvc.Login(ctx, "rootadmin@locatel.com", "pass1234")
	if err != nil {
		t.Fatalf("first login failed: %v", err)
	}
	if !firstLogin.IsFirstUser || firstLogin.User.Role != domain.RoleAdmin || !firstLogin.User.IsActive {
		t.Fatalf("expected first user to be active admin, got %+v", firstLogin.User)
	}
	rootID := firstLogin.User.ID

	if _, err := userSvc.CreateUser(ctx, domain.CreateUserInput{
		Username: "sin-arroba",
		FullName: "Sin Correo",
		Password: "secret",
		Role:     domain.RoleOperator,
	}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for non-email username, got %v", err)
	}

	op, err := userSvc.CreateUser(ctx, domain.CreateUserInput{
		Username: "operador1@locatel.com",
		FullName: "Operador Uno",
		Password: "secret",
		Role:     domain.RoleOperator,
	})
	if err != nil {
		t.Fatalf("create operator failed: %v", err)
	}
	if op.Role != domain.RoleOperator || !op.IsActive {
		t.Fatalf("unexpected operator state: %+v", op)
	}

	if _, err := userSvc.CreateUser(ctx, domain.CreateUserInput{
		Username: "OPERADOR1@LOCATEL.COM",
		FullName: "Duplicado",
		Password: "secret",
		Role:     domain.RoleOperator,
	}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected ErrConflict for duplicate username, got %v", err)
	}

	if _, err := userSvc.SetUserActive(ctx, rootID, rootID, false); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected ErrConflict when disabling self, got %v", err)
	}

	if _, err := userSvc.UpdateUser(ctx, rootID, rootID, domain.UpdateUserInput{
		Username: "rootadmin@locatel.com",
		FullName: "Root Admin",
		Role:     domain.RoleOperator,
	}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected ErrConflict when demoting last active admin, got %v", err)
	}

	secondAdmin, err := userSvc.CreateUser(ctx, domain.CreateUserInput{
		Username: "admin2@locatel.com",
		FullName: "Segundo Admin",
		Password: "password2",
		Role:     domain.RoleAdmin,
	})
	if err != nil {
		t.Fatalf("create second admin failed: %v", err)
	}

	demoted, err := userSvc.UpdateUser(ctx, rootID, secondAdmin.ID, domain.UpdateUserInput{
		Username: "admin2@locatel.com",
		FullName: "Segundo Operador",
		Role:     domain.RoleOperator,
		Password: "newpassword",
	})
	if err != nil {
		t.Fatalf("expected demote to succeed when another admin exists, got %v", err)
	}
	if demoted.Role != domain.RoleOperator {
		t.Fatalf("expected role operator, got %s", demoted.Role)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(demoted.PasswordHash), []byte("newpassword")); err != nil {
		t.Fatalf("expected updated password hash to match newpassword")
	}

	disabled, err := userSvc.SetUserActive(ctx, rootID, op.ID, false)
	if err != nil {
		t.Fatalf("disable operator failed: %v", err)
	}
	if disabled.IsActive {
		t.Fatalf("expected operator to be inactive")
	}

	if _, err := authSvc.Login(ctx, "operador1@locatel.com", "secret"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("expected disabled operator login to fail, got %v", err)
	}
	if _, err := authSvc.VerifyActiveUser(ctx, op.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected VerifyActiveUser to fail for disabled user, got %v", err)
	}

	reactivated, err := userSvc.SetUserActive(ctx, rootID, op.ID, true)
	if err != nil {
		t.Fatalf("reactivate operator failed: %v", err)
	}
	if !reactivated.IsActive {
		t.Fatalf("expected operator to be active again")
	}
}
