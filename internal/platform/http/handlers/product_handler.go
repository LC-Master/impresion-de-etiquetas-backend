package handlers

import (
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/services"
)

type ProductHandler struct {
	productService services.ProductService
}

func NewProductHandler(productService services.ProductService) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}

func (h *ProductHandler) GetFromERP(c *echo.Context) error {
	code := c.Param("code")
	if code == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "el código del producto es requerido"})
	}

	product, err := h.productService.GetProductFromERP(code)
	if err != nil {
		slog.Warn("failed to fetch product from ERP", "code", code, "error", err)
		return c.JSON(http.StatusBadGateway, map[string]string{"error": "No se pudo consultar el producto"})
	}

	return c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) GetImageFromERP(c *echo.Context) error {
	code := c.Param("code")
	if code == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "el código del producto es requerido"})
	}

	img, err := h.productService.GetProductImageFromERP(code)
	if err != nil {
		slog.Warn("failed to fetch product image from ERP", "code", code, "error", err)
		return c.JSON(http.StatusBadGateway, map[string]string{"error": "No se pudo obtener la imagen del producto"})
	}

	c.Response().Header().Set("Cache-Control", "public, max-age=86400")
	return c.Blob(http.StatusOK, "image/webp", img)
}

func (h *ProductHandler) GetFromVTEX(c *echo.Context) error {
	code := c.Param("code")
	if code == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "el código del producto es requerido"})
	}

	product, err := h.productService.GetProductFromVTEX(code)
	if err != nil {
		slog.Warn("failed to fetch product from VTEX", "code", code, "error", err)
		return c.JSON(http.StatusBadGateway, map[string]string{"error": "No se pudo consultar el producto"})
	}

	return c.JSON(http.StatusOK, product)
}
