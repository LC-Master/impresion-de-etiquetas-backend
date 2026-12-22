package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/erp"
	"github.com/lc-Master/impresion-etiquetas/internal/repository"
)

type ERPLiveService interface {
	GetProductLive(ctx context.Context, productCode string) (domain.ERPProductLive, error)
}

type erpLiveService struct {
	client        *erp.Client
	consultantURL url.URL
	vtexAPIURL    url.URL
	rmhRepo       repository.RMHRepository
}

func NewERPLiveService(
	client *erp.Client,
	consultantURL, vtexAPIURL url.URL,
	rmhRepo repository.RMHRepository,
) ERPLiveService {
	return &erpLiveService{
		client:        client,
		consultantURL: consultantURL,
		vtexAPIURL:    vtexAPIURL,
		rmhRepo:       rmhRepo,
	}
}

func (s *erpLiveService) GetProductLive(ctx context.Context, productCode string) (domain.ERPProductLive, error) {
	var empty domain.ERPProductLive

	code := strings.TrimSpace(productCode)
	if code == "" {
		return empty, fmt.Errorf("%w: el código del producto es requerido", domain.ErrInvalidInput)
	}

	fallbackCode := code
	var rmhLookupErr error

	if s.rmhRepo != nil {
		rmhCtx, rmhCancel := context.WithTimeout(ctx, 10*time.Second)
		usdRate, rateErr := s.rmhRepo.GetUSDRate(rmhCtx)
		item, itemErr := s.rmhRepo.GetItemByCode(rmhCtx, code)
		rmhCancel()

		if itemErr == nil && item != nil {
			if strings.TrimSpace(item.AliasCode) != "" {
				fallbackCode = strings.TrimSpace(item.AliasCode)
			}
			if rateErr == nil && usdRate > 0 {
				return domain.ERPProductLive{
					ProductConsultant: BuildProductConsultantFromRMH(*item, usdRate),
				}, nil
			}
			rmhLookupErr = rateErr
		} else {
			rmhLookupErr = itemErr
		}

		if rmhLookupErr != nil && !errors.Is(rmhLookupErr, domain.ErrNotFound) {
			slog.Warn("RMH lookup failed, falling back to consultant API", "code", code, "error", rmhLookupErr)
		}
	}

	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	u := s.consultantURL
	u.Path = "/api/check-price"
	q := u.Query()
	q.Set("code", fallbackCode)
	u.RawQuery = q.Encode()

	product, err := erp.GetWithContext[domain.ProductConsultant](reqCtx, s.client, u.String())
	if err != nil {
		if errors.Is(rmhLookupErr, domain.ErrNotFound) {
			return empty, domain.ErrNotFound
		}
		return empty, err
	}

	return domain.ERPProductLive{
		ProductConsultant: product,
	}, nil
}

func BuildProductConsultantFromRMH(item domain.RMHItemSnapshot, usdRate float64) domain.ProductConsultant {
	var barCode int64
	if v, err := strconv.ParseInt(strings.TrimSpace(item.AliasCode), 10, 64); err == nil && v > 0 {
		barCode = v
	}
	var articleCode int64
	if v, err := strconv.ParseInt(strings.TrimSpace(item.ItemLookupCode), 10, 64); err == nil && v > 0 {
		articleCode = v
	}

	basePrice := round2(item.Price)
	taxPct := item.TaxPercentage
	taxAmount := round2(item.Price * taxPct / 100.0)
	priceWithTax := round2(item.Price * (100.0 + taxPct) / 100.0)
	var refPrice float64
	if usdRate > 0 {
		refPrice = round2(priceWithTax / usdRate)
	}

	var promo *domain.Promotion
	if item.QuantityDiscountID > 0 {
		promoName := strings.TrimSpace(item.QDDescription)
		var namePtr *string
		if promoName != "" {
			n := promoName
			namePtr = &n
		}

		if item.QDQuantity1 == 1 && item.QDPercentOffPrice1 > 0 {
			promoBase := round2(item.Price * (100.0 - item.QDPercentOffPrice1) / 100.0)
			promoTax := round2(promoBase * taxPct / 100.0)
			promoWithTax := round2(promoBase * (100.0 + taxPct) / 100.0)
			var promoRef float64
			if usdRate > 0 {
				promoRef = round2(promoWithTax / usdRate)
			}
			savings := round2(priceWithTax - promoWithTax)
			dolarSavings := round2(refPrice - promoRef)
			discPct := round2(item.QDPercentOffPrice1)

			promo = &domain.Promotion{
				Name:               namePtr,
				BasePrice:          &promoBase,
				TaxAmount:          &promoTax,
				PriceWithTax:       &promoWithTax,
				ReferencePrice:     &promoRef,
				DolarSavings:       &dolarSavings,
				DiscountPercentage: &discPct,
				Savings:            &savings,
			}
		} else if namePtr != nil {
			promo = &domain.Promotion{
				Name: namePtr,
			}
		}
	}

	rate := domain.Rate{}
	if usdRate > 0 {
		r := usdRate
		rate.Dollar = &r
	}

	return domain.ProductConsultant{
		IsBlocked:   item.Inactive,
		BarCode:     barCode,
		ArticleCode: articleCode,
		Description: strings.TrimSpace(item.Description),
		Prices: domain.Prices{
			Base:           basePrice,
			Tax:            taxPct,
			TaxAmount:      &taxAmount,
			PriceWithTax:   priceWithTax,
			ReferencePrice: refPrice,
		},
		Promotion: promo,
		Rate:      rate,
	}
}
