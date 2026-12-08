package http

import "github.com/labstack/echo/v5"

func RegisterRoutes(e *echo.Echo, h *Handler) {
	e.GET("/print", h.Print)
	e.GET("/printers", h.GetPrinters)
}
