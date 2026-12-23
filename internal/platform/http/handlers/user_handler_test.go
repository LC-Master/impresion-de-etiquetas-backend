package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	appmw "github.com/lc-Master/impresion-etiquetas/internal/platform/http/middleware"
)

type stubUserService struct {
	listFn   func(ctx context.Context) ([]domain.User, error)
	createFn func(ctx context.Context, input domain.CreateUserInput) (*domain.User, error)
	updateFn func(ctx context.Context, actorID, targetID domain.UUID, input domain.UpdateUserInput) (*domain.User, error)
	statusFn func(ctx context.Context, actorID, targetID domain.UUID, isActive bool) (*domain.User, error)
}

func (s *stubUserService) ListUsers(ctx context.Context) ([]domain.User, error) {
	if s.listFn != nil {
		return s.listFn(ctx)
	}
	return []domain.User{}, nil
}

func (s *stubUserService) CreateUser(ctx context.Context, input domain.CreateUserInput) (*domain.User, error) {
	if s.createFn != nil {
		return s.createFn(ctx, input)
	}
	return &domain.User{ID: domain.NewUUID(), Username: input.Username, FullName: input.FullName, Role: input.Role, IsActive: true}, nil
}

func (s *stubUserService) UpdateUser(ctx context.Context, actorID, targetID domain.UUID, input domain.UpdateUserInput) (*domain.User, error) {
	if s.updateFn != nil {
		return s.updateFn(ctx, actorID, targetID, input)
	}
	return &domain.User{ID: targetID, Username: input.Username, FullName: input.FullName, Role: input.Role, IsActive: true}, nil
}

func (s *stubUserService) SetUserActive(ctx context.Context, actorID, targetID domain.UUID, isActive bool) (*domain.User, error) {
	if s.statusFn != nil {
		return s.statusFn(ctx, actorID, targetID, isActive)
	}
	return &domain.User{ID: targetID, IsActive: isActive}, nil
}

func TestUserSchemasValidate(t *testing.T) {
	validCreate := createUserRequest{
		Username: "carlos@locatel.com",
		FullName: "Carlos Perez",
		Password: "secret",
		Role:     domain.RoleOperator,
	}
	if issues := createUserSchema.Validate(&validCreate); len(issues) > 0 {
		t.Fatalf("expected valid createUserRequest, got %v", issues)
	}

	nonEmailCreate := createUserRequest{
		Username: "carlos",
		FullName: "Carlos Perez",
		Password: "secret",
		Role:     domain.RoleOperator,
	}
	if issues := createUserSchema.Validate(&nonEmailCreate); len(issues) == 0 {
		t.Fatalf("expected validation error for non-email username")
	}

	invalidRole := createUserRequest{
		Username: "carlos@locatel.com",
		FullName: "Carlos Perez",
		Password: "secret",
		Role:     "superadmin",
	}
	if issues := createUserSchema.Validate(&invalidRole); len(issues) == 0 {
		t.Fatalf("expected validation error for invalid role")
	}

	validUpdate := updateUserRequest{
		Username: "carlos@locatel.com",
		FullName: "Carlos Perez",
		Role:     domain.RoleAdmin,
		Password: "",
	}
	if issues := updateUserSchema.Validate(&validUpdate); len(issues) > 0 {
		t.Fatalf("expected valid updateUserRequest without password, got %v", issues)
	}

	flag := false
	validStatus := setUserStatusRequest{IsActive: &flag}
	if issues := setUserStatusSchema.Validate(&validStatus); len(issues) > 0 {
		t.Fatalf("expected valid setUserStatusRequest, got %v", issues)
	}

	nilStatus := setUserStatusRequest{IsActive: nil}
	if issues := setUserStatusSchema.Validate(&nilStatus); len(issues) == 0 {
		t.Fatalf("expected validation error for nil is_active")
	}
}

func TestUserHandlerEndpoints(t *testing.T) {
	actorID := domain.NewUUID()
	targetID := domain.NewUUID()

	e := echo.New()
	svc := &stubUserService{
		createFn: func(ctx context.Context, input domain.CreateUserInput) (*domain.User, error) {
			if input.Username == "dup" {
				return nil, domain.ErrConflict
			}
			return &domain.User{
				ID:       targetID,
				Username: input.Username,
				FullName: input.FullName,
				Role:     input.Role,
				IsActive: true,
			}, nil
		},
	}
	h := NewUserHandler(svc)

	withActor := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			c.Set(appmw.ContextUserIDKey, actorID)
			c.Set(appmw.ContextUserRoleKey, domain.RoleAdmin)
			return next(c)
		}
	}

	e.POST("/users", withActor(h.CreateUser))
	e.PUT("/users/:user_id", withActor(h.UpdateUser))
	e.PATCH("/users/:user_id/status", withActor(h.SetUserStatus))

	body, _ := json.Marshal(map[string]any{
		"username":  "maria@locatel.com",
		"full_name": "Maria Gomez",
		"password":  "clave123",
		"role":      "admin",
	})
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	badBody, _ := json.Marshal(map[string]any{
		"username":  "ab",
		"full_name": "M",
		"password":  "12",
		"role":      "otro",
	})
	req = httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(badBody))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid input, got %d", rec.Code)
	}

	statusBody, _ := json.Marshal(map[string]any{"is_active": false})
	req = httptest.NewRequest(http.MethodPatch, "/users/"+targetID.String()+"/status", bytes.NewReader(statusBody))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on set status, got %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPatch, "/users/not-a-uuid/status", bytes.NewReader(statusBody))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid uuid, got %d", rec.Code)
	}
}
