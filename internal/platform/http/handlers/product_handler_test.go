package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/domain"
)

type stubProductService struct {
	erpErr   error
	imageErr error
	vtexErr  error
}

func (s *stubProductService) GetProductFromVTEX(productCode string) (domain.VTEXProduct, error) {
	return domain.VTEXProduct{}, s.vtexErr
}

func (s *stubProductService) GetProductFromERP(productCode string) (domain.ProductConsultant, error) {
	return domain.ProductConsultant{}, s.erpErr
}

func (s *stubProductService) GetProductImageFromERP(productCode string) ([]byte, error) {
	return nil, s.imageErr
}

func TestProductHandlerDoesNotLeakUpstreamURLsOn502(t *testing.T) {
	e := echo.New()
	secretHost := "internal-erp.privado.local"
	svc := &stubProductService{
		erpErr:   errors.New(`Get "https://` + secretHost + `/api/check-price?code=123": dial tcp: i/o timeout`),
		imageErr: errors.New(`Get "https://` + secretHost + `/api/images/123.webp": connection refused`),
		vtexErr:  errors.New(`Get "https://` + secretHost + `/api/catalog": dial tcp: no such host`),
	}
	h := NewProductHandler(svc)

	e.GET("/api/products/erp/:code", h.GetFromERP)
	e.GET("/api/products/erp/:code/image", h.GetImageFromERP)
	e.GET("/api/products/vtex/:code", h.GetFromVTEX)

	paths := []string{
		"/api/products/erp/123",
		"/api/products/erp/123/image",
		"/api/products/vtex/123",
	}

	for _, path := range paths {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadGateway {
			t.Fatalf("%s: expected 502, got %d", path, rec.Code)
		}
		if strings.Contains(rec.Body.String(), secretHost) {
			t.Fatalf("%s: response leaked upstream host: %s", path, rec.Body.String())
		}
	}
}
