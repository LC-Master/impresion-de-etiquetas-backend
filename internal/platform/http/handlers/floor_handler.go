package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	appmw "github.com/lc-Master/impresion-etiquetas/internal/platform/http/middleware"
	"github.com/lc-Master/impresion-etiquetas/internal/services"
)

type FloorHandler struct {
	floorService services.FloorService
}

func NewFloorHandler(floorService services.FloorService) *FloorHandler {
	return &FloorHandler{floorService: floorService}
}

type createAisleRequest struct {
	Name      string `json:"name"`
	SortOrder int    `json:"sort_order"`
}

type updateAisleRequest struct {
	Name      string `json:"name"`
	SortOrder *int   `json:"sort_order"`
	IsActive  *bool  `json:"is_active"`
}

type createGondolaRequest struct {
	AisleID   domain.UUID `json:"aisle_id"`
	Name      string      `json:"name"`
	SortOrder int         `json:"sort_order"`
}

type updateGondolaRequest struct {
	AisleID   *domain.UUID `json:"aisle_id"`
	Name      string       `json:"name"`
	SortOrder *int         `json:"sort_order"`
	IsActive  *bool        `json:"is_active"`
}

type createLevelRequest struct {
	GondolaID domain.UUID `json:"gondola_id"`
	Name      string      `json:"name"`
	SortOrder int         `json:"sort_order"`
}

type updateLevelRequest struct {
	GondolaID *domain.UUID `json:"gondola_id"`
	Name      string       `json:"name"`
	SortOrder *int         `json:"sort_order"`
	IsActive  *bool        `json:"is_active"`
}

type reorderRequest struct {
	AisleID   *domain.UUID          `json:"aisle_id,omitempty"`
	GondolaID *domain.UUID          `json:"gondola_id,omitempty"`
	Items     []domain.ReorderEntry `json:"items"`
}

type addItemRequest struct {
	Barcode  string `json:"barcode"`
	SapCode  string `json:"sap_code"`
	Quantity int    `json:"quantity"`
}

type updateItemRequest struct {
	Quantity int `json:"quantity"`
}

func (h *FloorHandler) ListAisles(c *echo.Context) error {
	aisles, err := h.floorService.ListAisles(c.Request().Context())
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, aisles)
}

func (h *FloorHandler) CreateAisle(c *echo.Context) error {
	var req createAisleRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}
	aisle, err := h.floorService.CreateAisle(c.Request().Context(), req.Name, req.SortOrder)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusCreated, aisle)
}

func (h *FloorHandler) UpdateAisle(c *echo.Context) error {
	id, err := domain.ParseUUID(c.Param("aisle_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "aisle_id inválido"})
	}
	var req updateAisleRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}
	aisle, err := h.floorService.UpdateAisle(c.Request().Context(), id, req.Name, req.SortOrder, req.IsActive)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, aisle)
}

func (h *FloorHandler) DeleteAisle(c *echo.Context) error {
	id, err := domain.ParseUUID(c.Param("aisle_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "aisle_id inválido"})
	}
	if err := h.floorService.DeleteAisle(c.Request().Context(), id); err != nil {
		return mapServiceError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *FloorHandler) ReorderAisles(c *echo.Context) error {
	var req reorderRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}
	if err := h.floorService.ReorderAisles(c.Request().Context(), req.Items); err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func (h *FloorHandler) ListGondolas(c *echo.Context) error {
	rawAisleID := strings.TrimSpace(c.Param("aisle_id"))
	if rawAisleID == "" {
		rawAisleID = strings.TrimSpace(c.QueryParam("aisle_id"))
	}
	aisleID, err := domain.ParseUUID(rawAisleID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "aisle_id inválido"})
	}
	gondolas, err := h.floorService.ListGondolasByAisle(c.Request().Context(), aisleID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, gondolas)
}

func (h *FloorHandler) CreateGondola(c *echo.Context) error {
	var req createGondolaRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}
	if rawParam := strings.TrimSpace(c.Param("aisle_id")); rawParam != "" && req.AisleID.IsZero() {
		parsed, err := domain.ParseUUID(rawParam)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "aisle_id inválido"})
		}
		req.AisleID = parsed
	}
	gondola, err := h.floorService.CreateGondola(c.Request().Context(), req.AisleID, req.Name, req.SortOrder)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusCreated, gondola)
}

func (h *FloorHandler) UpdateGondola(c *echo.Context) error {
	id, err := domain.ParseUUID(c.Param("gondola_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "gondola_id inválido"})
	}
	var req updateGondolaRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}
	gondola, err := h.floorService.UpdateGondola(c.Request().Context(), id, req.AisleID, req.Name, req.SortOrder, req.IsActive)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, gondola)
}

func (h *FloorHandler) DeleteGondola(c *echo.Context) error {
	id, err := domain.ParseUUID(c.Param("gondola_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "gondola_id inválido"})
	}
	if err := h.floorService.DeleteGondola(c.Request().Context(), id); err != nil {
		return mapServiceError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *FloorHandler) ReorderGondolas(c *echo.Context) error {
	var req reorderRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}
	if err := h.floorService.ReorderGondolas(c.Request().Context(), req.AisleID, req.Items); err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func (h *FloorHandler) ListLevels(c *echo.Context) error {
	rawGondolaID := strings.TrimSpace(c.Param("gondola_id"))
	if rawGondolaID == "" {
		rawGondolaID = strings.TrimSpace(c.QueryParam("gondola_id"))
	}
	gondolaID, err := domain.ParseUUID(rawGondolaID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "gondola_id inválido"})
	}
	levels, err := h.floorService.ListLevelsByGondola(c.Request().Context(), gondolaID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, levels)
}

func (h *FloorHandler) CreateLevel(c *echo.Context) error {
	var req createLevelRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}
	if rawParam := strings.TrimSpace(c.Param("gondola_id")); rawParam != "" && req.GondolaID.IsZero() {
		parsed, err := domain.ParseUUID(rawParam)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "gondola_id inválido"})
		}
		req.GondolaID = parsed
	}
	level, err := h.floorService.CreateLevel(c.Request().Context(), req.GondolaID, req.Name, req.SortOrder)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusCreated, level)
}

func (h *FloorHandler) UpdateLevel(c *echo.Context) error {
	id, err := domain.ParseUUID(c.Param("level_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "level_id inválido"})
	}
	var req updateLevelRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}
	level, err := h.floorService.UpdateLevel(c.Request().Context(), id, req.GondolaID, req.Name, req.SortOrder, req.IsActive)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, level)
}

func (h *FloorHandler) DeleteLevel(c *echo.Context) error {
	id, err := domain.ParseUUID(c.Param("level_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "level_id inválido"})
	}
	if err := h.floorService.DeleteLevel(c.Request().Context(), id); err != nil {
		return mapServiceError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *FloorHandler) ReorderLevels(c *echo.Context) error {
	var req reorderRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}
	if err := h.floorService.ReorderLevels(c.Request().Context(), req.GondolaID, req.Items); err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func (h *FloorHandler) GetOpenListByLevel(c *echo.Context) error {
	levelID, err := domain.ParseUUID(c.Param("level_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "level_id inválido"})
	}
	userID, _ := appmw.GetUserID(c)
	list, err := h.floorService.GetOrCreateOpenList(c.Request().Context(), levelID, userID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, list)
}

func (h *FloorHandler) AddItemToLevel(c *echo.Context) error {
	levelID, err := domain.ParseUUID(c.Param("level_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "level_id inválido"})
	}
	var req addItemRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}
	userID, _ := appmw.GetUserID(c)
	item, err := h.floorService.AddItemToLevel(c.Request().Context(), levelID, userID, req.Barcode, req.SapCode, req.Quantity)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusCreated, item)
}

func (h *FloorHandler) UpdateListItem(c *echo.Context) error {
	listID, err := domain.ParseUUID(c.Param("list_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "list_id inválido"})
	}
	itemID, err := domain.ParseUUID(c.Param("item_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "item_id inválido"})
	}
	var req updateItemRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}
	item, err := h.floorService.UpdateItemQuantity(c.Request().Context(), listID, itemID, req.Quantity)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, item)
}

func (h *FloorHandler) DeleteListItem(c *echo.Context) error {
	listID, err := domain.ParseUUID(c.Param("list_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "list_id inválido"})
	}
	itemID, err := domain.ParseUUID(c.Param("item_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "item_id inválido"})
	}
	if err := h.floorService.DeleteItem(c.Request().Context(), listID, itemID); err != nil {
		return mapServiceError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *FloorHandler) ReorderListItems(c *echo.Context) error {
	listID, err := domain.ParseUUID(c.Param("list_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "list_id inválido"})
	}
	var req reorderRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}
	if err := h.floorService.ReorderItems(c.Request().Context(), listID, req.Items); err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func mapServiceError(c *echo.Context, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Los datos enviados no son válidos"})
	case errors.Is(err, domain.ErrHierarchyMismatch):
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "La ubicación no corresponde a una jerarquía válida y activa"})
	case errors.Is(err, domain.ErrNotFound):
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Recurso no encontrado"})
	case errors.Is(err, domain.ErrConflict):
		return c.JSON(http.StatusConflict, map[string]string{"error": "Ya existe un registro con esos datos"})
	default:
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate") {
			return c.JSON(http.StatusConflict, map[string]string{"error": "Ya existe un registro con ese nombre en esta ubicación"})
		}
		if strings.Contains(msg, "erp") || strings.Contains(msg, "status code not 200") || strings.Contains(msg, "consultar los productos") {
			return c.JSON(http.StatusBadGateway, map[string]string{"error": "No se encontró el producto solicitado"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Ocurrió un error interno en el servidor"})
	}
}
