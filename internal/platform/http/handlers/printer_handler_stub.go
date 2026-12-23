//go:build !windows

package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

type PrinterHandler struct{}

func NewPrinterHandler() *PrinterHandler {
	return &PrinterHandler{}
}

func (h *PrinterHandler) Print(c *echo.Context) error {
	return c.JSON(http.StatusNotImplemented, map[string]string{
		"error": "La impresión USB local solo está disponible en Windows",
	})
}

func (h *PrinterHandler) GetPrinters(c *echo.Context) error {
	return c.JSON(http.StatusOK, []string{})
}
