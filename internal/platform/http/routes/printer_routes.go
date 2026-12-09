package routes

import (
	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/http/handlers"
)

func RegisterPrinterRoutes(g *echo.Group, h *handlers.PrinterHandler) {
	g.GET("/print", h.Print)
	g.GET("/printers", h.GetPrinters)
}
