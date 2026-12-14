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

			c.Set(ContextUserIDKey, claims.UserID)
			c.Set(ContextAuthClaimsKey, claims)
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
