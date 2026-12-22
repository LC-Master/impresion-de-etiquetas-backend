package middleware

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"github.com/lc-Master/impresion-etiquetas/internal/services"
)

const (
	ContextUserIDKey     = "user_id"
	ContextUserRoleKey   = "user_role"
	ContextAuthClaimsKey = "auth_claims"
)

func JWTAuth(authService services.AuthService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			authHeader := strings.TrimSpace(c.Request().Header.Get("Authorization"))
			if authHeader == "" {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "token de autorización requerido",
				})
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "formato de token inválido",
				})
			}

			claims, err := authService.ParseToken(parts[1])
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "sesión inválida o expirada",
				})
			}

			activeUser, err := authService.VerifyActiveUser(c.Request().Context(), claims.UserID)
			if err != nil || activeUser == nil || !activeUser.IsActive {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "sesión inválida, expirada o usuario inhabilitado",
				})
			}

			claims.Role = activeUser.Role
			claims.Username = activeUser.Username
			claims.FullName = activeUser.FullName

			c.Set(ContextUserIDKey, activeUser.ID)
			c.Set(ContextUserRoleKey, activeUser.Role)
			c.Set(ContextAuthClaimsKey, claims)
			return next(c)
		}
	}
}

func RequireAdmin() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if GetUserRole(c) != domain.RoleAdmin {
				return c.JSON(http.StatusForbidden, map[string]string{
					"error": "no tienes permisos de administrador para acceder a este recurso",
				})
			}
			return next(c)
		}
	}
}

func GetUserID(c *echo.Context) (domain.UUID, bool) {
	val := c.Get(ContextUserIDKey)
	if val == nil {
		return domain.NilUUID, false
	}
	id, ok := val.(domain.UUID)
	return id, ok && !id.IsZero()
}

func GetUserRole(c *echo.Context) string {
	val := c.Get(ContextUserRoleKey)
	if val == nil {
		return ""
	}
	role, _ := val.(string)
	return role
}
