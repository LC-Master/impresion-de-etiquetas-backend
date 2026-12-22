package handlers

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	appmw "github.com/lc-Master/impresion-etiquetas/internal/platform/http/middleware"
	"github.com/lc-Master/impresion-etiquetas/internal/services"
)

type PrintHandler struct {
	printService services.PrintService
}

func NewPrintHandler(printService services.PrintService) *PrintHandler {
	return &PrintHandler{printService: printService}
}

type previewBatchRequest struct {
	Scope    string      `json:"scope"`
	TargetID domain.UUID `json:"target_id"`
}

type executeBatchRequest struct {
	Scope            string        `json:"scope"`
	TargetID         domain.UUID   `json:"target_id"`
	PrinterModel     string        `json:"printer_model"`
	LabelSize        string        `json:"label_size"`
	CertifiedItemIDs []domain.UUID `json:"certified_item_ids"`
}

type onDemandRequest struct {
	Code         string `json:"code"`
	Quantity     int    `json:"quantity"`
	PrinterModel string `json:"printer_model"`
	LabelSize    string `json:"label_size"`
	Certified    bool   `json:"certified"`
}

type printOutdatedRequest struct {
	PrinterModel string `json:"printer_model"`
	LabelSize    string `json:"label_size"`
}

type dispatchTCPRequest struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	ZPL  string `json:"zpl"`
}

func (h *PrintHandler) PreviewBatch(c *echo.Context) error {
	var req previewBatchRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}

	res, err := h.printService.PreviewBatch(c.Request().Context(), req.Scope, req.TargetID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, res)
}

func (h *PrintHandler) ExecuteBatch(c *echo.Context) error {
	var req executeBatchRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}

	userID, _ := appmw.GetUserID(c)
	res, err := h.printService.ExecuteBatch(
		c.Request().Context(),
		userID,
		req.Scope,
		req.TargetID,
		req.PrinterModel,
		req.LabelSize,
		req.CertifiedItemIDs,
	)
	if err != nil {
		var conflictErr *domain.PrintConflictError
		if errors.As(err, &conflictErr) {
			return c.JSON(http.StatusConflict, conflictErr)
		}
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, res)
}

func (h *PrintHandler) PrintOnDemand(c *echo.Context) error {
	var req onDemandRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}

	userID, _ := appmw.GetUserID(c)
	res, err := h.printService.PrintOnDemand(
		c.Request().Context(),
		userID,
		req.Code,
		req.Quantity,
		req.PrinterModel,
		req.LabelSize,
		req.Certified,
	)
	if err != nil {
		var conflictErr *domain.OnDemandConflictError
		if errors.As(err, &conflictErr) {
			return c.JSON(http.StatusConflict, conflictErr)
		}
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, res)
}

func (h *PrintHandler) PrintOutdated(c *echo.Context) error {
	var req printOutdatedRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}

	userID, _ := appmw.GetUserID(c)
	res, err := h.printService.PrintAllOutdated(
		c.Request().Context(),
		userID,
		req.PrinterModel,
		req.LabelSize,
	)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, res)
}

func (h *PrintHandler) DispatchTCP(c *echo.Context) error {
	var req dispatchTCPRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
	}

	if err := h.printService.DispatchTCP(c.Request().Context(), req.Host, req.Port, req.ZPL); err != nil {
		if errors.Is(err, domain.ErrInvalidInput) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusBadGateway, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "dispatched"})
}
