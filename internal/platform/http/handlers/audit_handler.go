package handlers

import (
	"errors"
	"net/http"

	"github.com/Oudwins/zog"
	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	appmw "github.com/lc-Master/impresion-etiquetas/internal/platform/http/middleware"
	"github.com/lc-Master/impresion-etiquetas/internal/services"
)

type AuditHandler struct {
	auditService services.RMHAuditService
}

func NewAuditHandler(auditService services.RMHAuditService) *AuditHandler {
	return &AuditHandler{auditService: auditService}
}

type updatePrintSettingsRequest struct {
	ToleranceMode  string  `json:"tolerance_mode" zog:"tolerance_mode"`
	ToleranceValue float64 `json:"tolerance_value" zog:"tolerance_value"`
	CronTime       string  `json:"cron_time" zog:"cron_time"`
}

type validateOnDemandRequest struct {
	Code string `json:"code" zog:"code"`
}

type floorStatusItemInput struct {
	ItemID  string `json:"item_id"`
	SapCode string `json:"sap_code"`
	Barcode string `json:"barcode"`
}

type floorItemsStatusRequest struct {
	Items []floorStatusItemInput `json:"items"`
}

var (
	updatePrintSettingsSchema = zog.Struct(zog.Shape{
		"ToleranceMode": zog.String().
			Trim().
			Required(zog.Message("El modo de tolerancia es obligatorio")).
			OneOf([]string{
				domain.ToleranceModeAmountUSD,
				domain.ToleranceModeAmountBS,
				domain.ToleranceModePercent,
			}, zog.Message("El modo de tolerancia debe ser amount_usd, amount_bs o percent")),
		"ToleranceValue": zog.Float64().
			GTE(0, zog.Message("El valor de tolerancia debe ser mayor o igual a 0")),
		"CronTime": zog.String().
			Trim().
			Optional(),
	})

	validateOnDemandSchema = zog.Struct(zog.Shape{
		"Code": zog.String().
			Trim().
			Required(zog.Message("El código EAN o SAP es obligatorio")).
			Min(1, zog.Message("El código EAN o SAP es obligatorio")).
			Max(64, zog.Message("El código no puede superar los 64 caracteres")),
	})
)

func (h *AuditHandler) GetPrintSettings(c *echo.Context) error {
	settings, err := h.auditService.GetPrintSettings(c.Request().Context())
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, settings)
}

func (h *AuditHandler) UpdatePrintSettings(c *echo.Context) error {
	var req updatePrintSettingsRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Los datos enviados no son válidos",
		})
	}
	if issues := updatePrintSettingsSchema.Validate(&req); len(issues) > 0 {
		msg, fields := formatZogIssues(issues)
		return c.JSON(http.StatusBadRequest, map[string]any{
			"error":  msg,
			"fields": fields,
		})
	}

	userID, _ := appmw.GetUserID(c)
	updated, err := h.auditService.UpdatePrintSettings(
		c.Request().Context(),
		userID,
		req.ToleranceMode,
		req.ToleranceValue,
		req.CronTime,
	)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidInput) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, updated)
}

func (h *AuditHandler) ValidateOnDemand(c *echo.Context) error {
	var req validateOnDemandRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Los datos enviados no son válidos",
		})
	}
	if issues := validateOnDemandSchema.Validate(&req); len(issues) > 0 {
		msg, fields := formatZogIssues(issues)
		return c.JSON(http.StatusBadRequest, map[string]any{
			"error":  msg,
			"fields": fields,
		})
	}

	res, err := h.auditService.ValidateOnDemand(c.Request().Context(), req.Code)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "No se encontró el producto",
			})
		}
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, res)
}

func (h *AuditHandler) ListPrintedItems(c *echo.Context) error {
	statusFilter := c.QueryParam("status")
	query := c.QueryParam("q")

	res, err := h.auditService.ListPrintedItemsWithStatus(c.Request().Context(), statusFilter, query)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, res)
}

func (h *AuditHandler) ListPriceAlerts(c *echo.Context) error {
	alertType := c.QueryParam("type")
	status := c.QueryParam("status")

	res, err := h.auditService.ListAlerts(c.Request().Context(), alertType, status)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, res)
}

func (h *AuditHandler) RunDailyAudit(c *echo.Context) error {
	summary, err := h.auditService.RunDailyAudit(c.Request().Context())
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, summary)
}

func (h *AuditHandler) EvaluateFloorItems(c *echo.Context) error {
	var req floorItemsStatusRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Los datos enviados no son válidos",
		})
	}
	if len(req.Items) == 0 {
		return c.JSON(http.StatusOK, map[string]any{
			"statuses": map[string]domain.RMHPriceEvaluation{},
		})
	}

	pairs := make([]services.CodeLookupPair, 0, len(req.Items))
	for _, it := range req.Items {
		if it.ItemID == "" {
			continue
		}
		pairs = append(pairs, services.CodeLookupPair{
			Key:     it.ItemID,
			SapCode: it.SapCode,
			EanCode: it.Barcode,
		})
	}

	evals, err := h.auditService.EvaluateBatchMap(c.Request().Context(), pairs)
	if err != nil {
		return mapServiceError(c, err)
	}

	return c.JSON(http.StatusOK, map[string]any{
		"statuses": evals,
	})
}
