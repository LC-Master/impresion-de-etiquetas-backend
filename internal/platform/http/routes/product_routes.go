package routes

import (
	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/http/handlers"
)

func RegisterProductRoutes(g *echo.Group, h *handlers.ProductHandler) {
	products := g.Group("/products")
	products.GET("/erp/:code", h.GetFromERP)
	products.GET("/erp/:code/image", h.GetImageFromERP)
	products.GET("/vtex/:code", h.GetFromVTEX)
}
