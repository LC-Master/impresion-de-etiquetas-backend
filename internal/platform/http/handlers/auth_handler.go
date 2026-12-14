package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Oudwins/zog"
	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	appmw "github.com/lc-Master/impresion-etiquetas/internal/platform/http/middleware"
	"github.com/lc-Master/impresion-etiquetas/internal/services"
)

type AuthHandler struct {
	authService services.AuthService
}

func NewAuthHandler(authService services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

type loginRequest struct {
	Username string `json:"username" zog:"username"`
	Password string `json:"password" zog:"password"`
}

type saveSecurityQuestionsRequest struct {
	Questions []domain.SecurityQuestionInput `json:"questions" zog:"questions"`
}

type recoveryQuestionsRequest struct {
	Username string `json:"username" zog:"username"`
}

type recoveryResetRequest struct {
	Username        string   `json:"username" zog:"username"`
	Answers         []string `json:"answers" zog:"answers"`
	NewPassword     string   `json:"new_password" zog:"new_password"`
	ConfirmPassword string   `json:"confirm_password" zog:"confirm_password"`
}

var (
	loginSchema = zog.Struct(zog.Shape{
		"username": zog.String().
			Trim().
			Required(zog.Message("El nombre de usuario es obligatorio")).
			Min(3, zog.Message("El nombre de usuario debe tener al menos 3 caracteres")).
			Max(50, zog.Message("El nombre de usuario no puede superar los 50 caracteres")),
		"password": zog.String().
			Required(zog.Message("La contraseña es obligatoria")).
			Min(4, zog.Message("La contraseña debe tener al menos 4 caracteres")).
			Max(100, zog.Message("La contraseña no puede superar los 100 caracteres")),
	})

	securityQuestionItemSchema = zog.Struct(zog.Shape{
		"question": zog.String().
			Trim().
			Required(zog.Message("La pregunta de seguridad es obligatoria")).
			Min(5, zog.Message("Cada pregunta debe tener al menos 5 caracteres")).
			Max(255, zog.Message("Cada pregunta no puede superar los 255 caracteres")),
		"answer": zog.String().
			Trim().
			Required(zog.Message("La respuesta de seguridad es obligatoria")).
			Min(2, zog.Message("Cada respuesta debe tener al menos 2 caracteres")).
			Max(120, zog.Message("Cada respuesta no puede superar los 120 caracteres")),
	})

	saveSecurityQuestionsSchema = zog.Struct(zog.Shape{
		"questions": zog.Slice(securityQuestionItemSchema).
			Required(zog.Message("Debes configurar exactamente 3 preguntas de seguridad")).
			Len(3, zog.Message("Debes configurar exactamente 3 preguntas de seguridad")),
	})

	recoveryQuestionsSchema = zog.Struct(zog.Shape{
		"username": zog.String().
			Trim().
			Required(zog.Message("Debes ingresar tu nombre de usuario")).
			Min(3, zog.Message("El nombre de usuario debe tener al menos 3 caracteres")).
			Max(50, zog.Message("El nombre de usuario no puede superar los 50 caracteres")),
	})

	recoveryResetSchema = zog.Struct(zog.Shape{
		"username": zog.String().
			Trim().
			Required(zog.Message("Debes ingresar tu nombre de usuario")).
			Min(3, zog.Message("El nombre de usuario debe tener al menos 3 caracteres")).
			Max(50, zog.Message("El nombre de usuario no puede superar los 50 caracteres")),
		"answers": zog.Slice(
			zog.String().
				Trim().
				Required(zog.Message("Todas las respuestas de seguridad son obligatorias")).
				Min(2, zog.Message("Cada respuesta debe tener al menos 2 caracteres")).
				Max(120, zog.Message("Cada respuesta no puede superar los 120 caracteres")),
		).
			Required(zog.Message("Debes responder las 3 preguntas de seguridad")).
			Len(3, zog.Message("Debes responder las 3 preguntas de seguridad")),
		"new_password": zog.String().
			Required(zog.Message("La nueva contraseña es obligatoria")).
			Min(4, zog.Message("La nueva contraseña debe tener al menos 4 caracteres")).
			Max(100, zog.Message("La nueva contraseña no puede superar los 100 caracteres")),
		"confirm_password": zog.String().
			Required(zog.Message("Debes confirmar la nueva contraseña")),
	})
)

func (h *AuthHandler) Status(c *echo.Context) error {
	hasUsers, err := h.authService.HasUsers(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "No se pudo verificar el estado inicial del sistema",
		})
	}
	return c.JSON(http.StatusOK, map[string]bool{
		"has_users": hasUsers,
	})
}

func (h *AuthHandler) Login(c *echo.Context) error {
	var req loginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "El formato de la solicitud es inválido",
		})
	}

	if issues := loginSchema.Validate(&req); len(issues) > 0 {
		msg, fields := formatZogIssues(issues)
		return c.JSON(http.StatusBadRequest, map[string]any{
			"error":  msg,
			"fields": fields,
		})
	}

	result, err := h.authService.Login(c.Request().Context(), req.Username, req.Password)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			return c.JSON(http.StatusUnauthorized, map[string]string{
				"error": "Usuario o contraseña incorrectos",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "No se pudo iniciar sesión. Intenta nuevamente",
		})
	}

	return c.JSON(http.StatusOK, result)
}

func (h *AuthHandler) Me(c *echo.Context) error {
	userID, ok := appmw.GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Debes iniciar sesión para continuar",
		})
	}

	profile, err := h.authService.GetProfile(c.Request().Context(), userID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return c.JSON(http.StatusUnauthorized, map[string]string{
				"error": "Tu sesión expiró o el usuario está inactivo",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "No se pudo obtener el perfil del usuario",
		})
	}

	return c.JSON(http.StatusOK, profile)
}

func (h *AuthHandler) SaveSecurityQuestions(c *echo.Context) error {
	userID, ok := appmw.GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Debes iniciar sesión para guardar tus preguntas de seguridad",
		})
	}

	var req saveSecurityQuestionsRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "El formato de la solicitud es inválido",
		})
	}

	if issues := saveSecurityQuestionsSchema.Validate(&req); len(issues) > 0 {
		msg, fields := formatZogIssues(issues)
		return c.JSON(http.StatusBadRequest, map[string]any{
			"error":  msg,
			"fields": fields,
		})
	}

	seen := make(map[string]struct{}, 3)
	for _, item := range req.Questions {
		key := strings.ToLower(strings.TrimSpace(item.Question))
		if _, exists := seen[key]; exists {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Las 3 preguntas de seguridad deben ser diferentes entre sí",
			})
		}
		seen[key] = struct{}{}
	}

	if err := h.authService.SaveSecurityQuestions(c.Request().Context(), userID, req.Questions); err != nil {
		if errors.Is(err, domain.ErrInvalidInput) {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Revisa las 3 preguntas y respuestas de seguridad",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "No se pudieron guardar las preguntas de seguridad",
		})
	}

	return c.JSON(http.StatusOK, map[string]any{
		"message":                  "Preguntas de seguridad guardadas correctamente",
		"needs_security_questions": false,
	})
}

func (h *AuthHandler) GetRecoveryQuestions(c *echo.Context) error {
	var req recoveryQuestionsRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "El formato de la solicitud es inválido",
		})
	}

	if issues := recoveryQuestionsSchema.Validate(&req); len(issues) > 0 {
		msg, fields := formatZogIssues(issues)
		return c.JSON(http.StatusBadRequest, map[string]any{
			"error":  msg,
			"fields": fields,
		})
	}

	questions, err := h.authService.GetRecoveryQuestions(c.Request().Context(), req.Username)
	if err != nil {
		if errors.Is(err, domain.ErrSecurityQuestionsNotSet) {
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "No se encontraron preguntas de seguridad configuradas para este usuario",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "No se pudieron consultar las preguntas de seguridad",
		})
	}

	return c.JSON(http.StatusOK, map[string]any{
		"username":  req.Username,
		"questions": questions,
	})
}

func (h *AuthHandler) ResetPassword(c *echo.Context) error {
	var req recoveryResetRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "El formato de la solicitud es inválido",
		})
	}

	if issues := recoveryResetSchema.Validate(&req); len(issues) > 0 {
		msg, fields := formatZogIssues(issues)
		return c.JSON(http.StatusBadRequest, map[string]any{
			"error":  msg,
			"fields": fields,
		})
	}

	if req.NewPassword != req.ConfirmPassword {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"error": "Las contraseñas no coinciden",
			"fields": map[string]string{
				"confirm_password": "Las contraseñas no coinciden",
			},
		})
	}

	err := h.authService.ResetPasswordWithSecurityQuestions(
		c.Request().Context(),
		req.Username,
		req.Answers,
		req.NewPassword,
	)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrSecurityQuestionsNotSet):
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "No se encontraron preguntas de seguridad configuradas para este usuario",
			})
		case errors.Is(err, domain.ErrSecurityAnswersInvalid):
			return c.JSON(http.StatusUnauthorized, map[string]string{
				"error": "Una o más respuestas de seguridad son incorrectas",
			})
		case errors.Is(err, domain.ErrInvalidInput):
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Completa correctamente todos los campos para restablecer la contraseña",
			})
		default:
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": "No se pudo restablecer la contraseña. Intenta nuevamente",
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Contraseña restablecida correctamente",
	})
}

func formatZogIssues(issues zog.ZogIssueList) (string, map[string]string) {
	fields := make(map[string]string, len(issues))
	firstMsg := "Revisa los datos ingresados"
	for _, issue := range issues {
		if issue == nil {
			continue
		}
		msg := strings.TrimSpace(issue.Message)
		if msg == "" {
			msg = "Valor inválido"
		}
		if firstMsg == "Revisa los datos ingresados" {
			firstMsg = msg
		}
		pathKey := strings.Join(issue.Path, ".")
		if pathKey != "" {
			if _, exists := fields[pathKey]; !exists {
				fields[pathKey] = msg
			}
		}
	}
	return firstMsg, fields
}
