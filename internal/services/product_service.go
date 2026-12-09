package services

import (
	"fmt"
	"net/url"

	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/erp"
)

type ProductService interface {
	GetProductFromVTEX(productCode string) (domain.VTEXProduct, error)
	GetProductFromERP(productCode string) (domain.ProductConsultant, error)
	GetProductImageFromERP(productCode string) ([]byte, error)
}

type productService struct {
	client        *erp.Client
	consultantURL url.URL
	vtexAPIURL    url.URL
}

func NewProductService(client *erp.Client, consultantURL, vtexAPIURL url.URL) ProductService {
	return &productService{
		client:        client,
		consultantURL: consultantURL,
		vtexAPIURL:    vtexAPIURL,
	}
}

func (s *productService) GetProductFromVTEX(productCode string) (domain.VTEXProduct, error) {
	var empty domain.VTEXProduct

	u := s.vtexAPIURL
	u.Path = "/api/catalog_system/pub/products/search"

	q := u.Query()
	q.Set("fq", fmt.Sprintf("skuId:%s", productCode))
	u.RawQuery = q.Encode()

	products, err := erp.Get[[]domain.VTEXProduct](s.client, u.String())
	if err != nil {
		return empty, err
	}

	if len(products) == 0 {
		return empty, fmt.Errorf("no se encontró el producto con código %s en VTEX", productCode)
	}

	return products[0], nil
}

func (s *productService) GetProductFromERP(productCode string) (domain.ProductConsultant, error) {
	var empty domain.ProductConsultant

	u := s.consultantURL
	u.Path = "/api/check-price"

	q := u.Query()
	q.Set("code", productCode)
	u.RawQuery = q.Encode()

	product, err := erp.Get[domain.ProductConsultant](s.client, u.String())
	if err != nil {
		return empty, err
	}

	return product, nil
}

func (s *productService) GetProductImageFromERP(productCode string) ([]byte, error) {
	u := s.consultantURL
	u.Path = fmt.Sprintf("/api/imagen/%s.webp", productCode)

	img, err := erp.GetBytes(s.client, u.String())
	if err != nil {
		return nil, err
	}
	return img, nil
}
