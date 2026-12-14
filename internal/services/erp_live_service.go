package services

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/erp"
)

type ERPLiveService interface {
	GetProductLive(ctx context.Context, productCode string) (domain.ERPProductLive, error)
}

type erpLiveService struct {
	client        *erp.Client
	consultantURL url.URL
	vtexAPIURL    url.URL
}

func NewERPLiveService(client *erp.Client, consultantURL, vtexAPIURL url.URL) ERPLiveService {
	return &erpLiveService{
		client:        client,
		consultantURL: consultantURL,
		vtexAPIURL:    vtexAPIURL,
	}
}

func (s *erpLiveService) GetProductLive(ctx context.Context, productCode string) (domain.ERPProductLive, error) {
	var empty domain.ERPProductLive

	code := strings.TrimSpace(productCode)
	if code == "" {
		return empty, fmt.Errorf("%w: el código del producto es requerido", domain.ErrInvalidInput)
	}

	if demo, ok := lookupDemoERPProduct(code); ok {
		return domain.ERPProductLive{
			ProductConsultant: demo,
		}, nil
	}

	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	u := s.consultantURL
	u.Path = "/api/check-price"
	q := u.Query()
	q.Set("code", code)
	u.RawQuery = q.Encode()

	product, err := erp.GetWithContext[domain.ProductConsultant](reqCtx, s.client, u.String())
	if err != nil {
		return empty, err
	}

	return domain.ERPProductLive{
		ProductConsultant: product,
	}, nil
}

func lookupDemoERPProduct(code string) (domain.ProductConsultant, bool) {
	now := time.Now()
	dollar := 56.0
	euro := 61.5
	switch code {
	case "1111":
		name := "DESCUENTO ESPECIAL"
		pricesTaxAmount := 21.82
		basePrice := 109.10
		taxAmount := 17.46
		priceWithTax := 126.56
		refPrice := 2.26
		dolarSavings := 0.57
		discountPct := 20.0
		savings := 31.64
		return domain.ProductConsultant{
			IsBlocked:   false,
			BarCode:     7591440409131,
			ArticleCode: 2107262,
			Description: "ELEMENTAL CREM MANOS TE VERDE",
			Prices: domain.Prices{
				Base:           136.38,
				Tax:            16,
				TaxAmount:      &pricesTaxAmount,
				PriceWithTax:   158.20,
				ReferencePrice: 2.83,
			},
			Promotion: &domain.Promotion{
				Name:               &name,
				BasePrice:          &basePrice,
				TaxAmount:          &taxAmount,
				PriceWithTax:       &priceWithTax,
				ReferencePrice:     &refPrice,
				DolarSavings:       &dolarSavings,
				DiscountPercentage: &discountPct,
				Savings:            &savings,
			},
			Rate: domain.Rate{
				ValidDate: &now,
				Dollar:    &dollar,
				Euro:      &euro,
			},
		}, true
	case "2222":
		name := "LLEVA 2 PAGA 1"
		pricesTaxAmount := 5.33
		return domain.ProductConsultant{
			IsBlocked:   false,
			BarCode:     7591127104540,
			ArticleCode: 2082146,
			Description: "COCA COLA REFRESCO ORIGINAL PE",
			Prices: domain.Prices{
				Base:           33.31,
				Tax:            16,
				TaxAmount:      &pricesTaxAmount,
				PriceWithTax:   38.64,
				ReferencePrice: 0.69,
			},
			Promotion: &domain.Promotion{
				Name: &name,
			},
			Rate: domain.Rate{
				ValidDate: &now,
				Dollar:    &dollar,
				Euro:      &euro,
			},
		}, true
	default:
		return domain.ProductConsultant{}, false
	}
}
