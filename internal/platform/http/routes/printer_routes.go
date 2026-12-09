package routes

import (
	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/http/handlers"
)

func RegisterPrinterRoutes(e *echo.Echo, h *handlers.PrinterHandler) {
	e.GET("/print", h.Print)
	e.GET("/printers", h.GetPrinters)
}
