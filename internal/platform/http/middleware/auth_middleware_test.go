package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/domain"
)

type stubAuthService struct {
	claims *domain.AuthClaims
	user   *domain.User
	err    error
}

func (s *stubAuthService) HasUsers(ctx context.Context) (bool, error) { return true, nil }
func (s *stubAuthService) Login(ctx context.Context, username, password string) (*domain.AuthLoginResult, error) {
	return nil, nil
}
func (s *stubAuthService) ParseToken(tokenString string) (*domain.AuthClaims, error) {
	if s.claims == nil {
		return nil, domain.ErrInvalidCredentials
	}
	cp := *s.claims
	return &cp, nil
}
func (s *stubAuthService) VerifyActiveUser(ctx context.Context, userID domain.UUID) (*domain.User, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.user, nil
}
func (s *stubAuthService) GetProfile(ctx context.Context, userID domain.UUID) (*domain.UserProfileResponse, error) {
	return nil, nil
}
func (s *stubAuthService) SaveSecurityQuestions(ctx context.Context, userID domain.UUID, items []domain.SecurityQuestionInput) error {
	return nil
}
func (s *stubAuthService) GetRecoveryQuestions(ctx context.Context, username string) ([]domain.PublicSecurityQuestion, error) {
	return nil, nil
}
func (s *stubAuthService) ResetPasswordWithSecurityQuestions(ctx context.Context, username string, answers []string, newPassword string) error {
	return nil
}

func TestJWTAuthAndRequireAdmin(t *testing.T) {
	uid := domain.NewUUID()

	tests := []struct {
		name       string
		stub       *stubAuthService
		withAdmin  bool
		wantStatus int
	}{
		{
			name: "active admin allowed on admin route",
			stub: &stubAuthService{
				claims: &domain.AuthClaims{UserID: uid, Role: domain.RoleAdmin},
				user:   &domain.User{ID: uid, Username: "boss", FullName: "Boss", Role: domain.RoleAdmin, IsActive: true},
			},
			withAdmin:  true,
			wantStatus: http.StatusOK,
		},
		{
			name: "active operator allowed on normal route",
			stub: &stubAuthService{
				claims: &domain.AuthClaims{UserID: uid, Role: domain.RoleOperator},
				user:   &domain.User{ID: uid, Username: "op", FullName: "Op", Role: domain.RoleOperator, IsActive: true},
			},
			withAdmin:  false,
			wantStatus: http.StatusOK,
		},
		{
			name: "active operator forbidden on admin route",
			stub: &stubAuthService{
				claims: &domain.AuthClaims{UserID: uid, Role: domain.RoleOperator},
				user:   &domain.User{ID: uid, Username: "op", FullName: "Op", Role: domain.RoleOperator, IsActive: true},
			},
			withAdmin:  true,
			wantStatus: http.StatusForbidden,
		},
		{
			name: "demoted user with stale admin token forbidden immediately",
			stub: &stubAuthService{
				claims: &domain.AuthClaims{UserID: uid, Role: domain.RoleAdmin},
				user:   &domain.User{ID: uid, Username: "exadmin", FullName: "Ex Admin", Role: domain.RoleOperator, IsActive: true},
			},
			withAdmin:  true,
			wantStatus: http.StatusForbidden,
		},
		{
			name: "disabled user rejected immediately with 401",
			stub: &stubAuthService{
				claims: &domain.AuthClaims{UserID: uid, Role: domain.RoleAdmin},
				err:    domain.ErrNotFound,
			},
			withAdmin:  false,
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := echo.New()
			g := e.Group("/test", JWTAuth(tc.stub))
			if tc.withAdmin {
				g = g.Group("", RequireAdmin())
			}
			g.GET("/ping", func(c *echo.Context) error {
				return c.String(http.StatusOK, "ok")
			})

			req := httptest.NewRequest(http.MethodGet, "/test/ping", nil)
			req.Header.Set("Authorization", "Bearer valid-token")
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d (%s)", tc.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}
}
