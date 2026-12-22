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

type UserHandler struct {
	userService services.UserService
}

func NewUserHandler(userService services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

type createUserRequest struct {
	Username string `json:"username" zog:"username"`
	FullName string `json:"full_name" zog:"full_name"`
	Password string `json:"password" zog:"password"`
	Role     string `json:"role" zog:"role"`
}

type updateUserRequest struct {
	Username string `json:"username" zog:"username"`
	FullName string `json:"full_name" zog:"full_name"`
	Role     string `json:"role" zog:"role"`
	Password string `json:"password" zog:"password"`
}

type setUserStatusRequest struct {
	IsActive *bool `json:"is_active" zog:"is_active"`
}

var (
	createUserSchema = zog.Struct(zog.Shape{
		"Username": zog.String().
			Trim().
			Required(zog.Message("El nombre de usuario es obligatorio")).
			Min(3, zog.Message("El nombre de usuario debe tener al menos 3 caracteres")).
			Max(50, zog.Message("El nombre de usuario no puede superar los 50 caracteres")),
		"FullName": zog.String().
			Trim().
			Required(zog.Message("El nombre completo es obligatorio")).
			Min(2, zog.Message("El nombre completo debe tener al menos 2 caracteres")).
			Max(120, zog.Message("El nombre completo no puede superar los 120 caracteres")),
		"Password": zog.String().
			Required(zog.Message("La contraseña es obligatoria")).
			Min(4, zog.Message("La contraseña debe tener al menos 4 caracteres")).
			Max(100, zog.Message("La contraseña no puede superar los 100 caracteres")),
		"Role": zog.String().
			Trim().
			Required(zog.Message("El rol es obligatorio")).
			OneOf([]string{domain.RoleAdmin, domain.RoleOperator}, zog.Message("El rol debe ser admin u operator")),
	})

	updateUserSchema = zog.Struct(zog.Shape{
		"Username": zog.String().
			Trim().
			Required(zog.Message("El nombre de usuario es obligatorio")).
			Min(3, zog.Message("El nombre de usuario debe tener al menos 3 caracteres")).
			Max(50, zog.Message("El nombre de usuario no puede superar los 50 caracteres")),
		"FullName": zog.String().
			Trim().
			Required(zog.Message("El nombre completo es obligatorio")).
			Min(2, zog.Message("El nombre completo debe tener al menos 2 caracteres")).
			Max(120, zog.Message("El nombre completo no puede superar los 120 caracteres")),
		"Role": zog.String().
			Trim().
			Required(zog.Message("El rol es obligatorio")).
			OneOf([]string{domain.RoleAdmin, domain.RoleOperator}, zog.Message("El rol debe ser admin u operator")),
		"Password": zog.String().
			Optional().
			Max(100, zog.Message("La contraseña no puede superar los 100 caracteres")),
	})

	setUserStatusSchema = zog.Struct(zog.Shape{
		"IsActive": zog.Ptr(zog.Bool()).
			NotNil(zog.Message("El estado del usuario es obligatorio")),
	})
)

func (h *UserHandler) ListUsers(c *echo.Context) error {
	users, err := h.userService.ListUsers(c.Request().Context())
	if err != nil {
		return mapUserError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]any{
		"users": users,
	})
}

func (h *UserHandler) CreateUser(c *echo.Context) error {
	var req createUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "El formato de la solicitud es inválido",
		})
	}
	req.Role = strings.ToLower(strings.TrimSpace(req.Role))

	if issues := createUserSchema.Validate(&req); len(issues) > 0 {
		msg, fields := formatZogIssues(issues)
		return c.JSON(http.StatusBadRequest, map[string]any{
			"error":  msg,
			"fields": fields,
		})
	}

	created, err := h.userService.CreateUser(c.Request().Context(), domain.CreateUserInput{
		Username: req.Username,
		FullName: req.FullName,
		Password: req.Password,
		Role:     req.Role,
	})
	if err != nil {
		return mapUserError(c, err)
	}
	return c.JSON(http.StatusCreated, created)
}

func (h *UserHandler) UpdateUser(c *echo.Context) error {
	targetID, err := domain.ParseUUID(c.Param("user_id"))
	if err != nil || targetID.IsZero() {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Identificador de usuario inválido",
		})
	}

	var req updateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "El formato de la solicitud es inválido",
		})
	}
	req.Role = strings.ToLower(strings.TrimSpace(req.Role))

	if issues := updateUserSchema.Validate(&req); len(issues) > 0 {
		msg, fields := formatZogIssues(issues)
		return c.JSON(http.StatusBadRequest, map[string]any{
			"error":  msg,
			"fields": fields,
		})
	}
	if req.Password != "" && len(req.Password) < 4 {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"error": "La contraseña debe tener al menos 4 caracteres",
			"fields": map[string]string{
				"password": "La contraseña debe tener al menos 4 caracteres",
			},
		})
	}

	actorID, _ := appmw.GetUserID(c)
	updated, err := h.userService.UpdateUser(c.Request().Context(), actorID, targetID, domain.UpdateUserInput{
		Username: req.Username,
		FullName: req.FullName,
		Role:     req.Role,
		Password: req.Password,
	})
	if err != nil {
		return mapUserError(c, err)
	}
	return c.JSON(http.StatusOK, updated)
}

func (h *UserHandler) SetUserStatus(c *echo.Context) error {
	targetID, err := domain.ParseUUID(c.Param("user_id"))
	if err != nil || targetID.IsZero() {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Identificador de usuario inválido",
		})
	}

	var req setUserStatusRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "El formato de la solicitud es inválido",
		})
	}

	if issues := setUserStatusSchema.Validate(&req); len(issues) > 0 {
		msg, fields := formatZogIssues(issues)
		return c.JSON(http.StatusBadRequest, map[string]any{
			"error":  msg,
			"fields": fields,
		})
	}

	actorID, _ := appmw.GetUserID(c)
	updated, err := h.userService.SetUserActive(c.Request().Context(), actorID, targetID, *req.IsActive)
	if err != nil {
		return mapUserError(c, err)
	}
	return c.JSON(http.StatusOK, updated)
}

func mapUserError(c *echo.Context, err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Usuario no encontrado"})
	case errors.Is(err, domain.ErrConflict):
		return c.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, domain.ErrInvalidInput):
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, domain.ErrForbidden):
		return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
	default:
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "No se pudo procesar la operación de usuario",
		})
	}
}
