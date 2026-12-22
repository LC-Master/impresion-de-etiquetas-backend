package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"github.com/lc-Master/impresion-etiquetas/internal/repository"
)

var cronTimePattern = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

type CodeLookupPair struct {
	Key     string
	SapCode string
	EanCode string
}

type RMHAuditService interface {
	GetPrintSettings(ctx context.Context) (*domain.PrintSettings, error)
	UpdatePrintSettings(ctx context.Context, userID domain.UUID, toleranceMode string, toleranceValue float64, cronTime string) (*domain.PrintSettings, error)
	ValidateOnDemand(ctx context.Context, code string) (*domain.OnDemandValidationResponse, error)
	EvaluateBySapOrEan(ctx context.Context, sapCode, eanCode string) (*domain.RMHPriceEvaluation, error)
	EvaluateBatchMap(ctx context.Context, pairs []CodeLookupPair) (map[string]domain.RMHPriceEvaluation, error)
	RecordPrintedItems(ctx context.Context, items []domain.PrintedItemUpsertInput) error
	ListPrintedItemsWithStatus(ctx context.Context, statusFilter string, query string) (*domain.PrintedItemsListResponse, error)
	ListAlerts(ctx context.Context, alertType string, status string) (*domain.PriceAlertsResponse, error)
	RunDailyAudit(ctx context.Context) (*domain.AuditRunSummary, error)
	SetScheduleUpdateHook(fn func())
}

type rmhAuditService struct {
	rmhRepo     repository.RMHRepository
	printedRepo repository.PrintedItemRepository
	erp         ERPLiveService

	hookMu             sync.RWMutex
	onScheduleUpdated  func()
}

func NewRMHAuditService(
	rmhRepo repository.RMHRepository,
	printedRepo repository.PrintedItemRepository,
	erp ERPLiveService,
) RMHAuditService {
	return &rmhAuditService{
		rmhRepo:     rmhRepo,
		printedRepo: printedRepo,
		erp:         erp,
	}
}

func (s *rmhAuditService) SetScheduleUpdateHook(fn func()) {
	s.hookMu.Lock()
	s.onScheduleUpdated = fn
	s.hookMu.Unlock()
}

func (s *rmhAuditService) GetPrintSettings(ctx context.Context) (*domain.PrintSettings, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return s.printedRepo.GetPrintSettings(dbCtx)
}

func (s *rmhAuditService) UpdatePrintSettings(
	ctx context.Context,
	userID domain.UUID,
	toleranceMode string,
	toleranceValue float64,
	cronTime string,
) (*domain.PrintSettings, error) {
	mode := strings.ToLower(strings.TrimSpace(toleranceMode))
	switch mode {
	case domain.ToleranceModeAmountUSD, domain.ToleranceModeAmountBS, domain.ToleranceModePercent:
	default:
		return nil, fmt.Errorf("%w: el modo de tolerancia debe ser amount_usd, amount_bs o percent", domain.ErrInvalidInput)
	}

	if math.IsNaN(toleranceValue) || math.IsInf(toleranceValue, 0) || toleranceValue < 0 {
		return nil, fmt.Errorf("%w: el valor de tolerancia debe ser mayor o igual a cero", domain.ErrInvalidInput)
	}

	cleanCron := strings.TrimSpace(cronTime)
	if cleanCron == "" {
		cleanCron = "07:00"
	}
	if !cronTimePattern.MatchString(cleanCron) {
		return nil, fmt.Errorf("%w: la hora del cron debe tener el formato HH:MM", domain.ErrInvalidInput)
	}

	var updatedBy *domain.UUID
	if !userID.IsZero() {
		uid := userID
		updatedBy = &uid
	}

	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	updated, err := s.printedRepo.UpdatePrintSettings(dbCtx, domain.PrintSettings{
		ID:             1,
		ToleranceMode:  mode,
		ToleranceValue: toleranceValue,
		CronTime:       cleanCron,
		UpdatedBy:      updatedBy,
	})
	if err != nil {
		return nil, err
	}

	s.hookMu.RLock()
	hook := s.onScheduleUpdated
	s.hookMu.RUnlock()
	if hook != nil {
		hook()
	}

	return updated, nil
}

func (s *rmhAuditService) ValidateOnDemand(ctx context.Context, code string) (*domain.OnDemandValidationResponse, error) {
	cleanCode := strings.TrimSpace(code)
	if cleanCode == "" {
		return nil, fmt.Errorf("%w: el código del producto es requerido", domain.ErrInvalidInput)
	}

	settings, err := s.GetPrintSettings(ctx)
	if err != nil {
		return nil, err
	}

	var product *domain.ProductConsultant
	var erpSap, erpEan, erpDesc string

	rmhCtx, rmhCancel := context.WithTimeout(ctx, 12*time.Second)
	usdRate, rateErr := s.rmhRepo.GetUSDRate(rmhCtx)
	var rmhItem *domain.RMHItemSnapshot
	var rmhErr error
	rmhItem, rmhErr = s.rmhRepo.GetItemByCode(rmhCtx, cleanCode)
	rmhCancel()

	if rmhItem != nil && rateErr == nil && usdRate > 0 {
		p := BuildProductConsultantFromRMH(*rmhItem, usdRate)
		product = &p
	} else {
		fallbackCode := cleanCode
		if rmhItem != nil && strings.TrimSpace(rmhItem.AliasCode) != "" {
			fallbackCode = strings.TrimSpace(rmhItem.AliasCode)
		}
		erpCtx, erpCancel := context.WithTimeout(ctx, 12*time.Second)
		live, erpErr := s.erp.GetProductLive(erpCtx, fallbackCode)
		erpCancel()
		if erpErr == nil {
			p := live.ProductConsultant
			product = &p
			erpDesc = strings.TrimSpace(p.Description)
			if p.ArticleCode > 0 {
				erpSap = strconv.FormatInt(p.ArticleCode, 10)
			}
			if p.BarCode > 0 {
				erpEan = strconv.FormatInt(p.BarCode, 10)
			}
			if rmhItem == nil && rateErr == nil && (erpSap != "" || erpEan != "") {
				retryCtx, retryCancel := context.WithTimeout(ctx, 10*time.Second)
				rmhItem, rmhErr = s.rmhRepo.GetItemBySapOrEan(retryCtx, erpSap, erpEan)
				retryCancel()
			}
		}
	}

	if rateErr != nil && product == nil {
		return nil, fmt.Errorf("no se pudo consultar la tasa de cambio: %w", rateErr)
	}
	if rmhErr != nil && !errors.Is(rmhErr, domain.ErrNotFound) && product == nil {
		return nil, fmt.Errorf("no se pudo consultar el producto: %w", rmhErr)
	}
	if rmhItem == nil && product == nil {
		return nil, domain.ErrNotFound
	}

	resolvedSap := erpSap
	resolvedEan := erpEan
	resolvedDesc := erpDesc
	if rmhItem != nil {
		if resolvedSap == "" {
			resolvedSap = strings.TrimSpace(rmhItem.ItemLookupCode)
		}
		if resolvedEan == "" {
			resolvedEan = strings.TrimSpace(rmhItem.AliasCode)
		}
		if resolvedDesc == "" {
			resolvedDesc = strings.TrimSpace(rmhItem.Description)
		}
	}
	if resolvedEan == "" && resolvedSap == "" {
		resolvedEan = cleanCode
	}

	dbCtx, dbCancel := context.WithTimeout(ctx, 10*time.Second)
	printed, printedErr := s.printedRepo.FindPrintedItemByCode(dbCtx, resolvedSap, resolvedEan)
	dbCancel()
	if printedErr != nil && !errors.Is(printedErr, domain.ErrNotFound) {
		return nil, printedErr
	}

	today := currentCaracasDate()
	eval := EvaluateRMHItem(rmhItem, printed, usdRate, *settings, today)

	return &domain.OnDemandValidationResponse{
		Code:        cleanCode,
		EanCode:     resolvedEan,
		SapCode:     resolvedSap,
		Description: resolvedDesc,
		Validation:  eval,
		Product:     product,
	}, nil
}

func (s *rmhAuditService) EvaluateBySapOrEan(ctx context.Context, sapCode, eanCode string) (*domain.RMHPriceEvaluation, error) {
	settings, err := s.GetPrintSettings(ctx)
	if err != nil {
		return nil, err
	}

	rmhCtx, rmhCancel := context.WithTimeout(ctx, 12*time.Second)
	usdRate, rateErr := s.rmhRepo.GetUSDRate(rmhCtx)
	var rmhItem *domain.RMHItemSnapshot
	var rmhErr error
	if rateErr == nil {
		rmhItem, rmhErr = s.rmhRepo.GetItemBySapOrEan(rmhCtx, sapCode, eanCode)
	}
	rmhCancel()

	if rateErr != nil {
		return nil, rateErr
	}
	if rmhErr != nil && !errors.Is(rmhErr, domain.ErrNotFound) {
		return nil, rmhErr
	}

	dbCtx, dbCancel := context.WithTimeout(ctx, 10*time.Second)
	printed, printedErr := s.printedRepo.FindPrintedItemByCode(dbCtx, sapCode, eanCode)
	dbCancel()
	if printedErr != nil && !errors.Is(printedErr, domain.ErrNotFound) {
		return nil, printedErr
	}

	eval := EvaluateRMHItem(rmhItem, printed, usdRate, *settings, currentCaracasDate())
	return &eval, nil
}

func (s *rmhAuditService) EvaluateBatchMap(ctx context.Context, pairs []CodeLookupPair) (map[string]domain.RMHPriceEvaluation, error) {
	result := make(map[string]domain.RMHPriceEvaluation, len(pairs))
	if len(pairs) == 0 {
		return result, nil
	}

	settings, err := s.GetPrintSettings(ctx)
	if err != nil {
		return nil, err
	}

	rmhCtx, rmhCancel := context.WithTimeout(ctx, 15*time.Second)
	usdRate, err := s.rmhRepo.GetUSDRate(rmhCtx)
	rmhCancel()
	if err != nil {
		return nil, err
	}

	dbCtx, dbCancel := context.WithTimeout(ctx, 15*time.Second)
	allPrinted, err := s.printedRepo.ListAllPrintedItems(dbCtx)
	dbCancel()
	if err != nil {
		return nil, err
	}

	bySap, byEan := buildPrintedLookupMaps(allPrinted)
	today := currentCaracasDate()

	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 5)

	seen := make(map[string]struct{}, len(pairs))
	for _, pair := range pairs {
		if pair.Key == "" {
			continue
		}
		if _, ok := seen[pair.Key]; ok {
			continue
		}
		seen[pair.Key] = struct{}{}

		wg.Add(1)
		go func(p CodeLookupPair) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			itemCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			rmhItem, rmhErr := s.rmhRepo.GetItemBySapOrEan(itemCtx, p.SapCode, p.EanCode)
			cancel()
			if rmhErr != nil && !errors.Is(rmhErr, domain.ErrNotFound) {
				slog.Warn("failed to query RMH item in batch preview", "sap", p.SapCode, "ean", p.EanCode, "error", rmhErr)
				return
			}

			printed := matchPrintedFromMaps(p.SapCode, p.EanCode, bySap, byEan)
			if printed == nil && rmhItem != nil {
				printed = matchPrintedFromMaps(rmhItem.ItemLookupCode, rmhItem.AliasCode, bySap, byEan)
			}

			eval := EvaluateRMHItem(rmhItem, printed, usdRate, *settings, today)
			mu.Lock()
			result[p.Key] = eval
			mu.Unlock()
		}(pair)
	}

	wg.Wait()
	return result, nil
}

func (s *rmhAuditService) RecordPrintedItems(ctx context.Context, items []domain.PrintedItemUpsertInput) error {
	if len(items) == 0 {
		return nil
	}

	dbCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	if err := s.printedRepo.UpsertPrintedItems(dbCtx, items); err != nil {
		return err
	}

	saps := make([]string, 0, len(items))
	eans := make([]string, 0, len(items))
	for _, item := range items {
		if strings.TrimSpace(item.SapCode) != "" {
			saps = append(saps, item.SapCode)
		}
		if strings.TrimSpace(item.EanCode) != "" {
			eans = append(eans, item.EanCode)
		}
	}

	return s.printedRepo.ResolveAlertsByCodes(dbCtx, saps, eans)
}

func (s *rmhAuditService) ListPrintedItemsWithStatus(ctx context.Context, statusFilter string, query string) (*domain.PrintedItemsListResponse, error) {
	settings, err := s.GetPrintSettings(ctx)
	if err != nil {
		return nil, err
	}

	dbCtx, dbCancel := context.WithTimeout(ctx, 15*time.Second)
	allPrinted, err := s.printedRepo.ListAllPrintedItems(dbCtx)
	dbCancel()
	if err != nil {
		return nil, err
	}

	resp := &domain.PrintedItemsListResponse{
		Items:          make([]domain.PrintedItemWithStatus, 0, len(allPrinted)),
		ToleranceMode:  settings.ToleranceMode,
		ToleranceValue: settings.ToleranceValue,
	}

	if len(allPrinted) == 0 {
		return resp, nil
	}

	rmhCtx, rmhCancel := context.WithTimeout(ctx, 90*time.Second)
	defer rmhCancel()

	usdRate, err := s.rmhRepo.GetUSDRate(rmhCtx)
	if err != nil {
		return nil, fmt.Errorf("no se pudo consultar la tasa USD en RMH: %w", err)
	}
	resp.USDRate = usdRate

	bySap, byEan := buildPrintedLookupMaps(allPrinted)
	includeAlias := hasPrintedWithoutSap(allPrinted)
	matchedSnapshots := make(map[domain.UUID]domain.RMHItemSnapshot, len(allPrinted))

	if err := s.rmhRepo.StreamFloorItems(rmhCtx, includeAlias, func(snap domain.RMHItemSnapshot) error {
		printed := matchPrintedFromMaps(snap.ItemLookupCode, snap.AliasCode, bySap, byEan)
		if printed == nil {
			return nil
		}
		if existing, exists := matchedSnapshots[printed.ID]; exists {
			if existing.Inactive && !snap.Inactive {
				matchedSnapshots[printed.ID] = snap
			}
			return nil
		}
		matchedSnapshots[printed.ID] = snap
		return nil
	}); err != nil {
		return nil, fmt.Errorf("no se pudo recorrer el inventario de RMH: %w", err)
	}

	today := currentCaracasDate()
	cleanFilter := strings.ToLower(strings.TrimSpace(statusFilter))
	cleanQuery := strings.ToLower(strings.TrimSpace(query))

	for i := range allPrinted {
		rec := allPrinted[i]
		var snapPtr *domain.RMHItemSnapshot
		if snap, ok := matchedSnapshots[rec.ID]; ok {
			sCopy := snap
			snapPtr = &sCopy
		}

		eval := EvaluateRMHItem(snapPtr, &rec, usdRate, *settings, today)
		if eval.IsPriceOutdated {
			resp.OutdatedCount++
		}
		if eval.RMHFound && !eval.HasInventory {
			resp.OutOfStockCnt++
		}

		itemWithStatus := domain.PrintedItemWithStatus{
			ID:              rec.ID,
			EanCode:         rec.EanCode,
			SapCode:         rec.SapCode,
			Description:     rec.Description,
			PriceBs:         rec.PriceBs,
			RefPriceUSD:     rec.RefPriceUSD,
			PrintedAt:       rec.PrintedAt,
			UpdatedAt:       rec.UpdatedAt,
			RMHFound:        eval.RMHFound,
			HasInventory:    eval.HasInventory,
			Inactive:        eval.Inactive,
			CurrentStock:    eval.CurrentStock,
			CurrentPriceBs:  eval.CurrentPriceBs,
			CurrentRefUSD:   eval.CurrentRefUSD,
			DiffBs:          eval.DiffBs,
			DiffUSD:         eval.DiffUSD,
			DiffPercent:     eval.DiffPercent,
			IsPriceOutdated: eval.IsPriceOutdated,
			IsPromoExpired:  eval.IsPromoExpired,
			SaleEndDate:     eval.SaleEndDate,
			Status:          eval.Status,
		}

		if cleanQuery != "" {
			matchesText := strings.Contains(strings.ToLower(rec.Description), cleanQuery) ||
				strings.Contains(strings.ToLower(rec.EanCode), cleanQuery) ||
				strings.Contains(strings.ToLower(rec.SapCode), cleanQuery)
			if !matchesText {
				continue
			}
		}

		if !matchesPrintedStatusFilter(cleanFilter, itemWithStatus) {
			continue
		}

		resp.Items = append(resp.Items, itemWithStatus)
	}

	resp.Total = len(resp.Items)
	return resp, nil
}

func (s *rmhAuditService) ListAlerts(ctx context.Context, alertType string, status string) (*domain.PriceAlertsResponse, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	summary, err := s.printedRepo.GetAlertSummary(dbCtx)
	if err != nil {
		return nil, err
	}

	effectiveStatus := strings.TrimSpace(status)
	if effectiveStatus == "" {
		effectiveStatus = domain.AlertStatusOpen
	}

	alerts, err := s.printedRepo.ListAlerts(dbCtx, alertType, effectiveStatus)
	if err != nil {
		return nil, err
	}

	return &domain.PriceAlertsResponse{
		Summary: *summary,
		Alerts:  alerts,
	}, nil
}

func (s *rmhAuditService) RunDailyAudit(ctx context.Context) (*domain.AuditRunSummary, error) {
	settings, err := s.GetPrintSettings(ctx)
	if err != nil {
		return nil, err
	}

	dbCtx, dbCancel := context.WithTimeout(ctx, 20*time.Second)
	allPrinted, err := s.printedRepo.ListAllPrintedItems(dbCtx)
	dbCancel()
	if err != nil {
		return nil, err
	}

	rmhCtx, rmhCancel := context.WithTimeout(ctx, 5*time.Minute)
	defer rmhCancel()

	usdRate, err := s.rmhRepo.GetUSDRate(rmhCtx)
	if err != nil {
		return nil, fmt.Errorf("no se pudo consultar la tasa USD en RMH: %w", err)
	}

	bySap, byEan := buildPrintedLookupMaps(allPrinted)
	includeAlias := hasPrintedWithoutSap(allPrinted)
	today := currentCaracasDate()
	runID := domain.NewUUID()
	now := time.Now().UTC()

	matchedPrintedIDs := make(map[domain.UUID]struct{}, len(allPrinted))
	alerts := make([]domain.PriceAlert, 0)
	scannedItems := 0
	priceDriftCount := 0
	promoExpiredCount := 0
	outOfStockCount := 0

	if len(allPrinted) > 0 {
		if err := s.rmhRepo.StreamFloorItems(rmhCtx, includeAlias, func(snap domain.RMHItemSnapshot) error {
			scannedItems++
			printed := matchPrintedFromMaps(snap.ItemLookupCode, snap.AliasCode, bySap, byEan)
			if printed == nil {
				return nil
			}
			if _, already := matchedPrintedIDs[printed.ID]; already {
				return nil
			}
			matchedPrintedIDs[printed.ID] = struct{}{}

			eval := EvaluateRMHItem(&snap, printed, usdRate, *settings, today)
			desc := printed.Description
			if desc == "" {
				desc = snap.Description
			}
			ean := printed.EanCode
			if ean == "" {
				ean = snap.AliasCode
			}
			sap := printed.SapCode
			if sap == "" {
				sap = snap.ItemLookupCode
			}

			printedBs := printed.PriceBs
			printedUSD := printed.RefPriceUSD

			if !eval.HasInventory {
				outOfStockCount++
				alerts = append(alerts, domain.PriceAlert{
					ID:             domain.NewUUID(),
					RunID:          runID,
					EanCode:        ean,
					SapCode:        sap,
					Description:    desc,
					AlertType:      domain.AlertTypeOutOfStock,
					PrintedPriceBs: &printedBs,
					CurrentPriceBs: eval.CurrentPriceBs,
					PrintedRefUSD:  &printedUSD,
					CurrentRefUSD:  eval.CurrentRefUSD,
					CurrentStock:   eval.CurrentStock,
					SaleEndDate:    snap.SaleEndDate,
					Status:         domain.AlertStatusOpen,
					CreatedAt:      now,
				})
				return nil
			}

			if eval.IsPriceOutdated {
				priceDriftCount++
				alerts = append(alerts, domain.PriceAlert{
					ID:             domain.NewUUID(),
					RunID:          runID,
					EanCode:        ean,
					SapCode:        sap,
					Description:    desc,
					AlertType:      domain.AlertTypePriceDrift,
					PrintedPriceBs: &printedBs,
					CurrentPriceBs: eval.CurrentPriceBs,
					PrintedRefUSD:  &printedUSD,
					CurrentRefUSD:  eval.CurrentRefUSD,
					CurrentStock:   eval.CurrentStock,
					SaleEndDate:    snap.SaleEndDate,
					Status:         domain.AlertStatusOpen,
					CreatedAt:      now,
				})
			}

			return nil
		}); err != nil {
			return nil, fmt.Errorf("error recorriendo RMH en auditoría diaria: %w", err)
		}
	}

	seenPromoSap := make(map[string]struct{})
	if err := s.rmhRepo.StreamExpiredPromotions(rmhCtx, func(snap domain.RMHItemSnapshot) error {
		key := snap.ItemLookupCode
		if key == "" {
			key = snap.AliasCode
		}
		if key != "" {
			if _, dup := seenPromoSap[key]; dup {
				return nil
			}
			seenPromoSap[key] = struct{}{}
		}

		currentBs, currentUSD := CalculateRMHPrices(snap, usdRate)
		printed := matchPrintedFromMaps(snap.ItemLookupCode, snap.AliasCode, bySap, byEan)

		var printedBs *float64
		var printedUSD *float64
		if printed != nil {
			b := printed.PriceBs
			u := printed.RefPriceUSD
			printedBs = &b
			printedUSD = &u
		}

		promoExpiredCount++
		alerts = append(alerts, domain.PriceAlert{
			ID:             domain.NewUUID(),
			RunID:          runID,
			EanCode:        snap.AliasCode,
			SapCode:        snap.ItemLookupCode,
			Description:    snap.Description,
			AlertType:      domain.AlertTypePromoExpired,
			PrintedPriceBs: printedBs,
			CurrentPriceBs: currentBs,
			PrintedRefUSD:  printedUSD,
			CurrentRefUSD:  currentUSD,
			CurrentStock:   snap.Quantity,
			SaleEndDate:    snap.SaleEndDate,
			Status:         domain.AlertStatusOpen,
			CreatedAt:      now,
		})
		return nil
	}); err != nil {
		return nil, fmt.Errorf("error consultando ofertas vencidas en RMH: %w", err)
	}

	saveCtx, saveCancel := context.WithTimeout(ctx, 30*time.Second)
	defer saveCancel()
	if err := s.printedRepo.ReplaceOpenAlerts(saveCtx, runID, alerts); err != nil {
		return nil, fmt.Errorf("error guardando alertas de auditoría: %w", err)
	}

	summary := &domain.AuditRunSummary{
		RunID:             runID,
		ScannedItems:      scannedItems,
		MatchedPrinted:    len(matchedPrintedIDs),
		PriceDriftCount:   priceDriftCount,
		PromoExpiredCount: promoExpiredCount,
		OutOfStockCount:   outOfStockCount,
		TotalAlerts:       len(alerts),
		USDRate:           usdRate,
		ExecutedAt:        now,
	}

	slog.Info("daily RMH price audit completed",
		"run_id", runID.String(),
		"scanned_items", summary.ScannedItems,
		"matched_printed", summary.MatchedPrinted,
		"price_drift", summary.PriceDriftCount,
		"promo_expired", summary.PromoExpiredCount,
		"out_of_stock", summary.OutOfStockCount,
		"total_alerts", summary.TotalAlerts,
		"usd_rate", summary.USDRate,
	)

	return summary, nil
}

func CalculateRMHPrices(item domain.RMHItemSnapshot, usdRate float64) (float64, float64) {
	basePrice := item.Price
	if item.QuantityDiscountID > 0 && item.QDQuantity1 == 1 && item.QDPercentOffPrice1 > 0 {
		basePrice = item.Price * (100.0 - item.QDPercentOffPrice1) / 100.0
	}
	priceBs := round2(basePrice * (100.0 + item.TaxPercentage) / 100.0)
	var refUSD float64
	if usdRate > 0 {
		refUSD = round2(priceBs / usdRate)
	}
	return priceBs, refUSD
}

func EvaluateRMHItem(
	item *domain.RMHItemSnapshot,
	printed *domain.PrintedItem,
	usdRate float64,
	settings domain.PrintSettings,
	today time.Time,
) domain.RMHPriceEvaluation {
	eval := domain.RMHPriceEvaluation{
		USDRate:        usdRate,
		ToleranceMode:  settings.ToleranceMode,
		ToleranceValue: settings.ToleranceValue,
		Status:         domain.ItemStatusNeverPrinted,
	}

	if printed != nil {
		eval.HasLastPrinted = true
		b := printed.PriceBs
		u := printed.RefPriceUSD
		t := printed.PrintedAt
		eval.PrintedPriceBs = &b
		eval.PrintedRefUSD = &u
		eval.LastPrintedAt = &t
	}

	if item == nil {
		eval.RMHFound = false
		eval.HasInventory = false
		eval.Status = domain.ItemStatusOutOfStock
		return eval
	}

	eval.RMHFound = true
	eval.Inactive = item.Inactive
	eval.CurrentStock = item.Quantity
	eval.HasInventory = !item.Inactive && item.Quantity > 0
	eval.SaleEndDate = item.SaleEndDate

	currentBs, currentUSD := CalculateRMHPrices(*item, usdRate)
	eval.CurrentPriceBs = currentBs
	eval.CurrentRefUSD = currentUSD
	eval.IsPromoExpired = eval.HasInventory && isPromoExpiredWithinWindow(item.SaleEndDate, today)

	if printed != nil {
		eval.DiffBs = round2(currentBs - printed.PriceBs)
		eval.DiffUSD = round2(currentUSD - printed.RefPriceUSD)

		if printed.RefPriceUSD > 0 {
			eval.DiffPercent = round2((math.Abs(currentUSD-printed.RefPriceUSD) / printed.RefPriceUSD) * 100.0)
		} else if printed.PriceBs > 0 {
			eval.DiffPercent = round2((math.Abs(currentBs-printed.PriceBs) / printed.PriceBs) * 100.0)
		} else if currentUSD > 0 || currentBs > 0 {
			eval.DiffPercent = 100.0
		}

		const eps = 1e-9
		switch settings.ToleranceMode {
		case domain.ToleranceModeAmountBS:
			eval.IsPriceOutdated = math.Abs(currentBs-printed.PriceBs) > settings.ToleranceValue+eps
		case domain.ToleranceModePercent:
			eval.IsPriceOutdated = eval.DiffPercent > settings.ToleranceValue+eps
		default:
			eval.IsPriceOutdated = math.Abs(currentUSD-printed.RefPriceUSD) > settings.ToleranceValue+eps
		}
	}

	switch {
	case eval.Inactive:
		eval.Status = domain.ItemStatusInactive
	case !eval.HasInventory:
		eval.Status = domain.ItemStatusOutOfStock
	case eval.IsPriceOutdated:
		eval.Status = domain.ItemStatusPriceOutdated
	case eval.IsPromoExpired:
		eval.Status = domain.ItemStatusPromoExpired
	case !eval.HasLastPrinted:
		eval.Status = domain.ItemStatusNeverPrinted
	default:
		eval.Status = domain.ItemStatusOK
	}

	eval.NeedsReprint = eval.IsPriceOutdated || eval.IsPromoExpired
	return eval
}

func isPromoExpiredWithinWindow(saleEnd *time.Time, today time.Time) bool {
	if saleEnd == nil || saleEnd.IsZero() {
		return false
	}
	endDate := time.Date(saleEnd.Year(), saleEnd.Month(), saleEnd.Day(), 0, 0, 0, 0, time.UTC)
	todayDate := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	minDate := todayDate.AddDate(0, 0, -7)
	return !endDate.After(todayDate) && !endDate.Before(minDate)
}

func currentCaracasDate() time.Time {
	loc, err := time.LoadLocation("America/Caracas")
	if err != nil {
		loc = time.FixedZone("VET", -4*3600)
	}
	return time.Now().In(loc)
}

func buildPrintedLookupMaps(items []domain.PrintedItem) (map[string]*domain.PrintedItem, map[string]*domain.PrintedItem) {
	bySap := make(map[string]*domain.PrintedItem, len(items))
	byEan := make(map[string]*domain.PrintedItem, len(items))
	for i := range items {
		item := &items[i]
		if sap := strings.TrimSpace(item.SapCode); sap != "" {
			if _, exists := bySap[sap]; !exists {
				bySap[sap] = item
			}
		}
		if ean := strings.TrimSpace(item.EanCode); ean != "" {
			if _, exists := byEan[ean]; !exists {
				byEan[ean] = item
			}
		}
	}
	return bySap, byEan
}

func matchPrintedFromMaps(sapCode, eanCode string, bySap, byEan map[string]*domain.PrintedItem) *domain.PrintedItem {
	if sap := strings.TrimSpace(sapCode); sap != "" {
		if item, ok := bySap[sap]; ok {
			return item
		}
	}
	if ean := strings.TrimSpace(eanCode); ean != "" {
		if item, ok := byEan[ean]; ok {
			return item
		}
	}
	return nil
}

func hasPrintedWithoutSap(items []domain.PrintedItem) bool {
	for i := range items {
		if strings.TrimSpace(items[i].SapCode) == "" && strings.TrimSpace(items[i].EanCode) != "" {
			return true
		}
	}
	return false
}

func matchesPrintedStatusFilter(filter string, item domain.PrintedItemWithStatus) bool {
	switch filter {
	case "", "all":
		return true
	case domain.ItemStatusPriceOutdated:
		return item.IsPriceOutdated
	case domain.ItemStatusOutOfStock:
		return item.RMHFound && !item.HasInventory
	case domain.ItemStatusPromoExpired:
		return item.IsPromoExpired
	case domain.ItemStatusOK:
		return item.Status == domain.ItemStatusOK
	default:
		return item.Status == filter
	}
}
