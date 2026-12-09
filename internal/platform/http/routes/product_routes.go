package routes

import (
	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/http/handlers"
)

func RegisterProductRoutes(e *echo.Echo, h *handlers.ProductHandler) {
	g := e.Group("/products")
	g.GET("/erp/:code", h.GetFromERP)
	g.GET("/vtex/:code", h.GetFromVTEX)
}
