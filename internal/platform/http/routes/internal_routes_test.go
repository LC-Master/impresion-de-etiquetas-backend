package routes

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/http/handlers"
	"github.com/lc-Master/impresion-etiquetas/internal/services"
)

type stubRouteAuthService struct {
	user *domain.User
}

func (s *stubRouteAuthService) HasUsers(ctx context.Context) (bool, error) { return true, nil }
func (s *stubRouteAuthService) Login(ctx context.Context, username, password string) (*domain.AuthLoginResult, error) {
	return nil, nil
}
func (s *stubRouteAuthService) ParseToken(tokenString string) (*domain.AuthClaims, error) {
	return &domain.AuthClaims{UserID: s.user.ID, Username: s.user.Username, Role: s.user.Role}, nil
}
func (s *stubRouteAuthService) VerifyActiveUser(ctx context.Context, userID domain.UUID) (*domain.User, error) {
	return s.user, nil
}
func (s *stubRouteAuthService) GetProfile(ctx context.Context, userID domain.UUID) (*domain.UserProfileResponse, error) {
	return nil, nil
}
func (s *stubRouteAuthService) SaveSecurityQuestions(ctx context.Context, userID domain.UUID, items []domain.SecurityQuestionInput) error {
	return nil
}
func (s *stubRouteAuthService) GetRecoveryQuestions(ctx context.Context, username string) ([]domain.PublicSecurityQuestion, error) {
	return nil, nil
}
func (s *stubRouteAuthService) ResetPasswordWithSecurityQuestions(ctx context.Context, username string, answers []string, newPassword string) error {
	return nil
}

type stubRouteAuditService struct{}

func (s *stubRouteAuditService) GetPrintSettings(ctx context.Context) (*domain.PrintSettings, error) {
	return &domain.PrintSettings{
		ToleranceMode:  domain.ToleranceModeAmountUSD,
		ToleranceValue: 0.05,
		CronTime:       "07:00",
	}, nil
}
func (s *stubRouteAuditService) UpdatePrintSettings(ctx context.Context, userID domain.UUID, mode string, value float64, cronTime string) (*domain.PrintSettings, error) {
	return &domain.PrintSettings{
		ToleranceMode:  mode,
		ToleranceValue: value,
		CronTime:       cronTime,
	}, nil
}
func (s *stubRouteAuditService) ValidateOnDemand(ctx context.Context, code string) (*domain.OnDemandValidationResponse, error) {
	return &domain.OnDemandValidationResponse{}, nil
}
func (s *stubRouteAuditService) EvaluateBySapOrEan(ctx context.Context, sapCode, eanCode string) (*domain.RMHPriceEvaluation, error) {
	return &domain.RMHPriceEvaluation{}, nil
}
func (s *stubRouteAuditService) EvaluateBatchMap(ctx context.Context, pairs []services.CodeLookupPair) (map[string]domain.RMHPriceEvaluation, error) {
	return map[string]domain.RMHPriceEvaluation{}, nil
}
func (s *stubRouteAuditService) RecordPrintedItems(ctx context.Context, items []domain.PrintedItemUpsertInput) error {
	return nil
}
func (s *stubRouteAuditService) ListPrintedItemsWithStatus(ctx context.Context, statusFilter, query string) (*domain.PrintedItemsListResponse, error) {
	return &domain.PrintedItemsListResponse{Items: []domain.PrintedItemWithStatus{}}, nil
}
func (s *stubRouteAuditService) ListAlerts(ctx context.Context, alertType, status string) (*domain.PriceAlertsResponse, error) {
	return &domain.PriceAlertsResponse{Alerts: []domain.PriceAlert{}}, nil
}
func (s *stubRouteAuditService) RunDailyAudit(ctx context.Context) (*domain.AuditRunSummary, error) {
	return &domain.AuditRunSummary{}, nil
}
func (s *stubRouteAuditService) SetScheduleUpdateHook(fn func()) {}

type stubRoutePrintService struct{}

func (s *stubRoutePrintService) PreviewBatch(ctx context.Context, scope string, targetID domain.UUID) (*domain.PrintPreviewResponse, error) {
	return &domain.PrintPreviewResponse{}, nil
}
func (s *stubRoutePrintService) ExecuteBatch(ctx context.Context, userID domain.UUID, scope string, targetID domain.UUID, printerModel string, labelSize string, certifiedItemIDs []domain.UUID) (*domain.PrintExecuteResponse, error) {
	return &domain.PrintExecuteResponse{}, nil
}
func (s *stubRoutePrintService) PrintOnDemand(ctx context.Context, userID domain.UUID, code string, quantity int, printerModel string, labelSize string, certified bool) (*domain.OnDemandPrintResponse, error) {
	return &domain.OnDemandPrintResponse{}, nil
}
func (s *stubRoutePrintService) PrintAllOutdated(ctx context.Context, userID domain.UUID, printerModel string, labelSize string) (*domain.PrintExecuteResponse, error) {
	return &domain.PrintExecuteResponse{}, nil
}
func (s *stubRoutePrintService) DispatchTCP(ctx context.Context, host string, port int, zpl string) error {
	return nil
}

type stubRouteUserService struct{}

func (s *stubRouteUserService) ListUsers(ctx context.Context) ([]domain.User, error) {
	return []domain.User{}, nil
}
func (s *stubRouteUserService) CreateUser(ctx context.Context, input domain.CreateUserInput) (*domain.User, error) {
	return &domain.User{}, nil
}
func (s *stubRouteUserService) UpdateUser(ctx context.Context, actorID, targetID domain.UUID, input domain.UpdateUserInput) (*domain.User, error) {
	return &domain.User{}, nil
}
func (s *stubRouteUserService) SetUserActive(ctx context.Context, actorID, targetID domain.UUID, isActive bool) (*domain.User, error) {
	return &domain.User{}, nil
}

func TestAuditAndPrintSettingsRoleAuthorization(t *testing.T) {
	operatorUser := &domain.User{
		ID:       domain.NewUUID(),
		Username: "op@locatel.com",
		FullName: "Operador",
		Role:     domain.RoleOperator,
		IsActive: true,
	}
	adminUser := &domain.User{
		ID:       domain.NewUUID(),
		Username: "admin@locatel.com",
		FullName: "Admin",
		Role:     domain.RoleAdmin,
		IsActive: true,
	}

	buildRouter := func(u *domain.User) *echo.Echo {
		e := echo.New()
		authSvc := &stubRouteAuthService{user: u}
		RegisterInternalRoutes(
			e,
			authSvc,
			handlers.NewAuthHandler(authSvc),
			handlers.NewUserHandler(&stubRouteUserService{}),
			handlers.NewFloorHandler(nil),
			handlers.NewPrintHandler(&stubRoutePrintService{}),
			handlers.NewAuditHandler(&stubRouteAuditService{}),
		)
		return e
	}

	settingsBody := `{"tolerance_mode":"amount_usd","tolerance_value":0.10,"cron_time":"07:30"}`
	outdatedBody := `{"printer_model":"Zebra ZT230","label_size":"45x25"}`

	tests := []struct {
		name       string
		user       *domain.User
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{"operator can view price alerts", operatorUser, http.MethodGet, "/api/v1/internal/price-alerts", "", http.StatusOK},
		{"operator can view printed items", operatorUser, http.MethodGet, "/api/v1/internal/printed-items", "", http.StatusOK},
		{"operator can run daily audit", operatorUser, http.MethodPost, "/api/v1/internal/price-alerts/run", "", http.StatusOK},
		{"operator can print outdated labels", operatorUser, http.MethodPost, "/api/v1/internal/print/outdated", outdatedBody, http.StatusOK},
		{"operator forbidden to read print settings", operatorUser, http.MethodGet, "/api/v1/internal/print-settings", "", http.StatusForbidden},
		{"operator forbidden to update print settings", operatorUser, http.MethodPut, "/api/v1/internal/print-settings", settingsBody, http.StatusForbidden},
		{"operator forbidden to list users", operatorUser, http.MethodGet, "/api/v1/internal/users", "", http.StatusForbidden},
		{"admin can read print settings", adminUser, http.MethodGet, "/api/v1/internal/print-settings", "", http.StatusOK},
		{"admin can update print settings", adminUser, http.MethodPut, "/api/v1/internal/print-settings", settingsBody, http.StatusOK},
		{"admin can list users", adminUser, http.MethodGet, "/api/v1/internal/users", "", http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := buildRouter(tc.user)
			var bodyReader *bytes.Reader
			if tc.body != "" {
				bodyReader = bytes.NewReader([]byte(tc.body))
			} else {
				bodyReader = bytes.NewReader(nil)
			}
			req := httptest.NewRequest(tc.method, tc.path, bodyReader)
			req.Header.Set("Authorization", "Bearer valid-token")
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("expected %d, got %d (%s)", tc.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}
}
