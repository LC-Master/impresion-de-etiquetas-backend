package handlers

import (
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
		return c.JSON(http.StatusBadGateway, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) GetFromVTEX(c *echo.Context) error {
	code := c.Param("code")
	if code == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "el código del producto es requerido"})
	}

	product, err := h.productService.GetProductFromVTEX(code)
	if err != nil {
		return c.JSON(http.StatusBadGateway, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, product)
}
