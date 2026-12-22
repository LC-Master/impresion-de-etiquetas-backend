package services

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"github.com/lc-Master/impresion-etiquetas/internal/repository"
)

type PrintService interface {
	PreviewBatch(ctx context.Context, scope string, targetID domain.UUID) (*domain.PrintPreviewResponse, error)
	ExecuteBatch(ctx context.Context, userID domain.UUID, scope string, targetID domain.UUID, printerModel string, labelSize string, certifiedItemIDs []domain.UUID) (*domain.PrintExecuteResponse, error)
	PrintOnDemand(ctx context.Context, userID domain.UUID, code string, quantity int, printerModel string, labelSize string, certified bool) (*domain.OnDemandPrintResponse, error)
	PrintAllOutdated(ctx context.Context, userID domain.UUID, printerModel string, labelSize string) (*domain.PrintExecuteResponse, error)
	DispatchTCP(ctx context.Context, host string, port int, zpl string) error
}

type printService struct {
	printRepo repository.PrintRepository
	floorRepo repository.FloorRepository
	erp       ERPLiveService
	zpl       ZPLBuilder
	audit     RMHAuditService
}

func NewPrintService(
	printRepo repository.PrintRepository,
	floorRepo repository.FloorRepository,
	erp ERPLiveService,
	zpl ZPLBuilder,
	audit RMHAuditService,
) PrintService {
	return &printService{
		printRepo: printRepo,
		floorRepo: floorRepo,
		erp:       erp,
		zpl:       zpl,
		audit:     audit,
	}
}

func (s *printService) PreviewBatch(ctx context.Context, scope string, targetID domain.UUID) (*domain.PrintPreviewResponse, error) {
	rows, err := s.fetchBatchRows(ctx, scope, targetID)
	if err != nil {
		return nil, err
	}

	items, skipped, err := s.hydrateBatchWithERP(ctx, rows)
	if err != nil {
		return nil, err
	}

	totalLabels := 0
	requiresCert := false
	pendingIDs := make([]domain.UUID, 0)
	for _, item := range items {
		totalLabels += item.Quantity
		if item.RequiresCertification {
			requiresCert = true
			pendingIDs = append(pendingIDs, item.ItemID)
		}
	}

	return &domain.PrintPreviewResponse{
		Scope:                  scope,
		TargetID:               targetID,
		Items:                  items,
		SkippedItems:           skipped,
		TotalLabels:            totalLabels,
		RequiresCertification:  requiresCert,
		PendingCertificationID: pendingIDs,
	}, nil
}

func (s *printService) ExecuteBatch(
	ctx context.Context,
	userID domain.UUID,
	scope string,
	targetID domain.UUID,
	printerModel string,
	labelSize string,
	certifiedItemIDs []domain.UUID,
) (*domain.PrintExecuteResponse, error) {
	rows, err := s.fetchBatchRows(ctx, scope, targetID)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return &domain.PrintExecuteResponse{
			ZPL:            "",
			TotalLabels:    0,
			CertifiedCount: 0,
		}, nil
	}

	items, skipped, err := s.hydrateBatchWithERP(ctx, rows)
	if err != nil {
		return nil, err
	}

	certifiedSet := make(map[domain.UUID]struct{}, len(certifiedItemIDs))
	for _, id := range certifiedItemIDs {
		certifiedSet[id] = struct{}{}
	}

	certs := make([]domain.PrintCertification, 0)
	modelName := strings.TrimSpace(printerModel)
	if modelName == "" {
		modelName = "Zebra ZT230"
	}

	size := NormalizeLabelSize(labelSize)
	var zplBuilder strings.Builder
	totalLabels := 0
	printedUpserts := make([]domain.PrintedItemUpsertInput, 0, len(items))
	now := time.Now().UTC()

	for _, item := range items {
		totalLabels += item.Quantity
		fallbackBarcode := derefString(item.Barcode)
		fallbackSap := derefString(item.SapCode)

		if item.RequiresCertification {
			if _, ok := certifiedSet[item.ItemID]; ok {
				var uid *domain.UUID
				if !userID.IsZero() {
					u := userID
					uid = &u
				}
				lid := item.ListID
				certs = append(certs, domain.PrintCertification{
					ID:            domain.NewUUID(),
					UserID:        uid,
					ListID:        &lid,
					Barcode:       item.Barcode,
					SapCode:       item.SapCode,
					Description:   item.Description,
					RecordedStock: item.CurrentStock,
					Quantity:      item.Quantity,
					PrinterModel:  modelName,
					CreatedAt:     now,
				})
			}
		}

		if item.Product != nil {
			zplBuilder.WriteString(s.zpl.BuildFromProductWithSize(*item.Product, fallbackBarcode, fallbackSap, item.Quantity, size))
		} else {
			zplBuilder.WriteString(s.zpl.BuildLabel(ZPLLabelInput{
				Variant:     LabelVariantRegular,
				Size:        size,
				Description: item.Description,
				Barcode:     fallbackBarcode,
				SapCode:     fallbackSap,
				BaseRef:     item.CurrentReferencePrice,
				FinalRef:    item.CurrentReferencePrice,
				Quantity:    item.Quantity,
			}))
		}

		eanCode := fallbackBarcode
		sapCode := fallbackSap
		if item.Product != nil {
			if item.Product.BarCode > 0 {
				eanCode = strconv.FormatInt(item.Product.BarCode, 10)
			}
			if item.Product.ArticleCode > 0 {
				sapCode = strconv.FormatInt(item.Product.ArticleCode, 10)
			}
		}

		priceBs := item.CurrentPrice
		refUSD := item.CurrentReferencePrice
		if item.Validation != nil && item.Validation.RMHFound {
			priceBs = item.Validation.CurrentPriceBs
			refUSD = item.Validation.CurrentRefUSD
		}

		printedUpserts = append(printedUpserts, domain.PrintedItemUpsertInput{
			EanCode:     eanCode,
			SapCode:     sapCode,
			Description: item.Description,
			PriceBs:     priceBs,
			RefPriceUSD: refUSD,
			PrintedAt:   now,
		})
	}

	zplOutput := zplBuilder.String()
	if strings.TrimSpace(zplOutput) != "" {
		if len(certs) > 0 {
			certCtx, certCancel := context.WithTimeout(ctx, 10*time.Second)
			if err := s.printRepo.SavePrintCertifications(certCtx, certs); err != nil {
				slog.Warn("failed to save batch print certifications", "error", err)
			}
			certCancel()
		}
		if s.audit != nil {
			if err := s.audit.RecordPrintedItems(ctx, printedUpserts); err != nil {
				slog.Warn("failed to record batch printed items", "error", err)
			}
		}
	}

	return &domain.PrintExecuteResponse{
		ZPL:            zplOutput,
		TotalLabels:    totalLabels,
		CertifiedCount: len(certs),
		SkippedItems:   skipped,
	}, nil
}

func (s *printService) PrintOnDemand(
	ctx context.Context,
	userID domain.UUID,
	code string,
	quantity int,
	printerModel string,
	labelSize string,
	certified bool,
) (*domain.OnDemandPrintResponse, error) {
	cleanCode := strings.TrimSpace(code)
	if cleanCode == "" {
		return nil, fmt.Errorf("%w: el código del producto es requerido", domain.ErrInvalidInput)
	}
	if quantity <= 0 {
		quantity = 1
	}

	erpCtx, erpCancel := context.WithTimeout(ctx, 15*time.Second)
	defer erpCancel()

	live, err := s.erp.GetProductLive(erpCtx, cleanCode)
	if err != nil {
		return nil, err
	}

	barcodeStr := ""
	if live.BarCode > 0 {
		barcodeStr = strconv.FormatInt(live.BarCode, 10)
	}
	sapStr := ""
	if live.ArticleCode > 0 {
		sapStr = strconv.FormatInt(live.ArticleCode, 10)
	}
	if barcodeStr == "" && sapStr == "" {
		barcodeStr = cleanCode
	}

	var eval *domain.RMHPriceEvaluation
	if s.audit != nil {
		rmhEval, evalErr := s.audit.EvaluateBySapOrEan(ctx, sapStr, barcodeStr)
		if evalErr != nil {
			slog.Warn("failed to validate RMH on-demand item", "code", cleanCode, "error", evalErr)
		} else {
			eval = rmhEval
		}
	}

	recordedStock := 0.0
	if eval != nil && eval.RMHFound {
		recordedStock = eval.CurrentStock
		if !eval.HasInventory && !certified {
			msg := fmt.Sprintf("El producto no tiene inventario disponible (stock actual: %.0f). Confirma si deseas imprimirlo de todos modos.", eval.CurrentStock)
			if eval.Inactive {
				msg = "El producto se encuentra inactivo en el sistema. Confirma si deseas imprimirlo de todos modos."
			}
			return nil, &domain.OnDemandConflictError{
				Message:       msg,
				RecordedStock: eval.CurrentStock,
				Product:       live.ProductConsultant,
				Validation:    eval,
			}
		}
	}

	size := NormalizeLabelSize(labelSize)
	zpl := s.zpl.BuildFromProductWithSize(live.ProductConsultant, barcodeStr, sapStr, quantity, size)

	if strings.TrimSpace(zpl) != "" {
		now := time.Now().UTC()
		if certified && eval != nil && eval.RMHFound && !eval.HasInventory {
			modelName := strings.TrimSpace(printerModel)
			if modelName == "" {
				modelName = "Zebra ZT230"
			}
			var uid *domain.UUID
			if !userID.IsZero() {
				u := userID
				uid = &u
			}
			var bPtr, sPtr *string
			if barcodeStr != "" {
				b := barcodeStr
				bPtr = &b
			}
			if sapStr != "" {
				sp := sapStr
				sPtr = &sp
			}
			certCtx, certCancel := context.WithTimeout(ctx, 10*time.Second)
			if err := s.printRepo.SavePrintCertifications(certCtx, []domain.PrintCertification{{
				ID:            domain.NewUUID(),
				UserID:        uid,
				Barcode:       bPtr,
				SapCode:       sPtr,
				Description:   live.Description,
				RecordedStock: recordedStock,
				Quantity:      quantity,
				PrinterModel:  modelName,
				CreatedAt:     now,
			}}); err != nil {
				slog.Warn("failed to save on-demand print certification", "error", err)
			}
			certCancel()
		}

		if s.audit != nil {
			priceBs := live.Prices.PriceWithTax
			refUSD := live.Prices.ReferencePrice
			if live.Promotion != nil {
				if live.Promotion.PriceWithTax != nil && *live.Promotion.PriceWithTax > 0 {
					priceBs = *live.Promotion.PriceWithTax
				}
				if live.Promotion.ReferencePrice != nil && *live.Promotion.ReferencePrice > 0 {
					refUSD = *live.Promotion.ReferencePrice
				}
			}
			if eval != nil && eval.RMHFound {
				priceBs = eval.CurrentPriceBs
				refUSD = eval.CurrentRefUSD
			}

			if err := s.audit.RecordPrintedItems(ctx, []domain.PrintedItemUpsertInput{{
				EanCode:     barcodeStr,
				SapCode:     sapStr,
				Description: live.Description,
				PriceBs:     priceBs,
				RefPriceUSD: refUSD,
				PrintedAt:   now,
			}}); err != nil {
				slog.Warn("failed to record on-demand printed item", "code", cleanCode, "error", err)
			}
		}
	}

	return &domain.OnDemandPrintResponse{
		ZPL:           zpl,
		Product:       live.ProductConsultant,
		RecordedStock: recordedStock,
		Certified:     certified,
		Validation:    eval,
	}, nil
}

func (s *printService) PrintAllOutdated(
	ctx context.Context,
	_ domain.UUID,
	_ string,
	labelSize string,
) (*domain.PrintExecuteResponse, error) {
	if s.audit == nil {
		return nil, fmt.Errorf("%w: el servicio de auditoría no está disponible", domain.ErrInvalidInput)
	}

	listed, err := s.audit.ListPrintedItemsWithStatus(ctx, domain.ItemStatusPriceOutdated, "")
	if err != nil {
		return nil, err
	}

	type outdatedTarget struct {
		EanCode     string
		SapCode     string
		Description string
		PriceBs     float64
		RefUSD      float64
	}

	targets := make([]outdatedTarget, 0, len(listed.Items))
	seen := make(map[string]struct{}, len(listed.Items))
	for _, it := range listed.Items {
		if !it.IsPriceOutdated || !it.HasInventory {
			continue
		}
		key := strings.TrimSpace(it.SapCode)
		if key == "" {
			key = strings.TrimSpace(it.EanCode)
		}
		if key == "" {
			continue
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		targets = append(targets, outdatedTarget{
			EanCode:     strings.TrimSpace(it.EanCode),
			SapCode:     strings.TrimSpace(it.SapCode),
			Description: strings.TrimSpace(it.Description),
			PriceBs:     it.CurrentPriceBs,
			RefUSD:      it.CurrentRefUSD,
		})
	}

	if len(targets) == 0 {
		return &domain.PrintExecuteResponse{
			ZPL:            "",
			TotalLabels:    0,
			CertifiedCount: 0,
		}, nil
	}

	type erpFetchResult struct {
		prod *domain.ProductConsultant
	}
	erpResults := make([]erpFetchResult, len(targets))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 5)
	for i, t := range targets {
		wg.Add(1)
		go func(idx int, tgt outdatedTarget) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			code := tgt.EanCode
			if code == "" {
				code = tgt.SapCode
			}
			erpCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
			live, erpErr := s.erp.GetProductLive(erpCtx, code)
			cancel()
			if erpErr == nil {
				p := live.ProductConsultant
				erpResults[idx].prod = &p
			}
		}(i, t)
	}
	wg.Wait()

	size := NormalizeLabelSize(labelSize)
	var zplBuilder strings.Builder
	now := time.Now().UTC()
	upserts := make([]domain.PrintedItemUpsertInput, 0, len(targets))

	for i, t := range targets {
		ean := t.EanCode
		sap := t.SapCode
		desc := t.Description

		if erpResults[i].prod != nil {
			p := *erpResults[i].prod
			zplBuilder.WriteString(s.zpl.BuildFromProductWithSize(p, ean, sap, 1, size))
			if p.BarCode > 0 {
				ean = strconv.FormatInt(p.BarCode, 10)
			}
			if p.ArticleCode > 0 {
				sap = strconv.FormatInt(p.ArticleCode, 10)
			}
			if strings.TrimSpace(p.Description) != "" {
				desc = strings.TrimSpace(p.Description)
			}
		} else {
			zplBuilder.WriteString(s.zpl.BuildLabel(ZPLLabelInput{
				Variant:     LabelVariantRegular,
				Size:        size,
				Description: desc,
				Barcode:     ean,
				SapCode:     sap,
				BaseRef:     t.RefUSD,
				FinalRef:    t.RefUSD,
				Quantity:    1,
			}))
		}

		upserts = append(upserts, domain.PrintedItemUpsertInput{
			EanCode:     ean,
			SapCode:     sap,
			Description: desc,
			PriceBs:     t.PriceBs,
			RefPriceUSD: t.RefUSD,
			PrintedAt:   now,
		})
	}

	zplOutput := zplBuilder.String()
	if strings.TrimSpace(zplOutput) != "" {
		if err := s.audit.RecordPrintedItems(ctx, upserts); err != nil {
			slog.Warn("failed to record outdated batch printed items", "error", err)
		}
	}

	return &domain.PrintExecuteResponse{
		ZPL:            zplOutput,
		TotalLabels:    len(targets),
		CertifiedCount: 0,
	}, nil
}

func (s *printService) DispatchTCP(ctx context.Context, host string, port int, zpl string) error {
	cleanHost := strings.TrimSpace(host)
	if cleanHost == "" {
		return fmt.Errorf("%w: ingresa la dirección IP de la impresora", domain.ErrInvalidInput)
	}
	if port <= 0 {
		port = 9100
	}
	if port > 65535 {
		return fmt.Errorf("%w: el puerto TCP no es válido", domain.ErrInvalidInput)
	}
	if strings.TrimSpace(zpl) == "" {
		return fmt.Errorf("%w: no hay contenido ZPL para imprimir", domain.ErrInvalidInput)
	}

	dialCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	addr := net.JoinHostPort(cleanHost, strconv.Itoa(port))
	dialer := &net.Dialer{Timeout: 4 * time.Second}
	conn, err := dialer.DialContext(dialCtx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("no se pudo conectar a la impresora en %s", addr)
	}
	defer conn.Close()

	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	payload := []byte(zpl)
	written := 0
	for written < len(payload) {
		n, err := conn.Write(payload[written:])
		if err != nil {
			return fmt.Errorf("error enviando la etiqueta a la impresora %s", addr)
		}
		written += n
	}

	return nil
}

func (s *printService) fetchBatchRows(ctx context.Context, scope string, targetID domain.UUID) ([]domain.BatchPrintItemRow, error) {
	if targetID.IsZero() {
		return nil, fmt.Errorf("%w: ubicación inválida", domain.ErrInvalidInput)
	}
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	switch strings.ToLower(strings.TrimSpace(scope)) {
	case "gondola":
		if _, err := s.floorRepo.GetGondolaByID(dbCtx, targetID); err != nil {
			return nil, err
		}
		return s.printRepo.GetOpenItemsByGondola(dbCtx, targetID)
	case "level":
		if _, err := s.floorRepo.GetLevelHierarchy(dbCtx, targetID); err != nil {
			return nil, err
		}
		return s.printRepo.GetOpenItemsByLevel(dbCtx, targetID)
	default:
		return nil, fmt.Errorf("%w: el alcance debe ser góndola o nivel", domain.ErrInvalidInput)
	}
}

func (s *printService) hydrateBatchWithERP(ctx context.Context, rows []domain.BatchPrintItemRow) ([]domain.PrintPreviewItem, []domain.PrintSkippedItem, error) {
	if len(rows) == 0 {
		return make([]domain.PrintPreviewItem, 0), make([]domain.PrintSkippedItem, 0), nil
	}

	uniqueCodes := make([]string, 0, len(rows))
	seen := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		code := lookupCodeForRow(row)
		if code == "" {
			continue
		}
		if _, ok := seen[code]; !ok {
			seen[code] = struct{}{}
			uniqueCodes = append(uniqueCodes, code)
		}
	}

	type lookupResult struct {
		live domain.ERPProductLive
		err  error
	}

	results := make(map[string]lookupResult, len(uniqueCodes))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 5)

	for _, code := range uniqueCodes {
		wg.Add(1)
		go func(c string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			erpCtx, erpCancel := context.WithTimeout(ctx, 15*time.Second)
			defer erpCancel()

			live, err := s.erp.GetProductLive(erpCtx, c)
			mu.Lock()
			results[c] = lookupResult{live: live, err: err}
			mu.Unlock()
		}(code)
	}
	wg.Wait()

	previewItems := make([]domain.PrintPreviewItem, 0, len(rows))
	skippedItems := make([]domain.PrintSkippedItem, 0)
	lookupPairs := make([]CodeLookupPair, 0, len(rows))
	for _, row := range rows {
		code := lookupCodeForRow(row)
		res, ok := results[code]
		if !ok || res.err != nil {
			if ok && res.err != nil {
				slog.Warn("skipping batch item that failed product lookup", "code", code, "item_id", row.ItemID.String(), "error", res.err)
			}
			reason := "Sin código EAN o SAP registrado"
			if code != "" {
				reason = fmt.Sprintf("No se encontró el producto (%s)", code)
			}
			skippedItems = append(skippedItems, domain.PrintSkippedItem{
				ItemID:      row.ItemID,
				LevelName:   row.LevelName,
				Barcode:     row.Barcode,
				SapCode:     row.SapCode,
				Description: row.Description,
				Quantity:    row.Quantity,
				Reason:      reason,
			})
			continue
		}

		p := res.live.ProductConsultant
		prodPtr := &p
		price := p.Prices.PriceWithTax
		refPrice := p.Prices.ReferencePrice
		desc := row.Description
		sapStr := derefString(row.SapCode)
		eanStr := derefString(row.Barcode)

		if p.Promotion != nil {
			if p.Promotion.PriceWithTax != nil && *p.Promotion.PriceWithTax > 0 {
				price = *p.Promotion.PriceWithTax
			}
			if p.Promotion.ReferencePrice != nil && *p.Promotion.ReferencePrice > 0 {
				refPrice = *p.Promotion.ReferencePrice
			}
		}
		if strings.TrimSpace(p.Description) != "" {
			desc = p.Description
		}
		if p.ArticleCode > 0 {
			sapStr = strconv.FormatInt(p.ArticleCode, 10)
		}
		if p.BarCode > 0 {
			eanStr = strconv.FormatInt(p.BarCode, 10)
		}

		lookupKey := sapStr + "|" + eanStr
		lookupPairs = append(lookupPairs, CodeLookupPair{
			Key:     lookupKey,
			SapCode: sapStr,
			EanCode: eanStr,
		})

		previewItems = append(previewItems, domain.PrintPreviewItem{
			ItemID:                row.ItemID,
			ListID:                row.ListID,
			LevelID:               row.LevelID,
			LevelName:             row.LevelName,
			LevelSortOrder:        row.LevelSortOrder,
			ItemSortOrder:         row.ItemSortOrder,
			Barcode:               row.Barcode,
			SapCode:               row.SapCode,
			Description:           desc,
			Quantity:              row.Quantity,
			CurrentStock:          0,
			HasInventory:          true,
			CurrentPrice:          price,
			CurrentReferencePrice: refPrice,
			RequiresCertification: false,
			Product:               prodPtr,
		})
	}

	if s.audit != nil && len(lookupPairs) > 0 {
		evalMap, evalErr := s.audit.EvaluateBatchMap(ctx, lookupPairs)
		if evalErr != nil {
			slog.Warn("failed to hydrate batch items with RMH", "error", evalErr)
		} else {
			for i := range previewItems {
				if eval, ok := evalMap[lookupPairs[i].Key]; ok {
					eCopy := eval
					previewItems[i].Validation = &eCopy
					if eval.RMHFound {
						previewItems[i].CurrentStock = eval.CurrentStock
						previewItems[i].HasInventory = eval.HasInventory
						previewItems[i].Inactive = eval.Inactive
						previewItems[i].IsPriceOutdated = eval.IsPriceOutdated
						previewItems[i].PrintedPriceBs = eval.PrintedPriceBs
						previewItems[i].PrintedRefUSD = eval.PrintedRefUSD
						previewItems[i].LastPrintedAt = eval.LastPrintedAt
						previewItems[i].RequiresCertification = !eval.HasInventory
					}
				}
			}
		}
	}

	return previewItems, skippedItems, nil
}

func lookupCodeForRow(row domain.BatchPrintItemRow) string {
	if row.Barcode != nil && strings.TrimSpace(*row.Barcode) != "" {
		return strings.TrimSpace(*row.Barcode)
	}
	if row.SapCode != nil && strings.TrimSpace(*row.SapCode) != "" {
		return strings.TrimSpace(*row.SapCode)
	}
	return ""
}

func derefString(ptr *string) string {
	if ptr == nil {
		return ""
	}
	return strings.TrimSpace(*ptr)
}
