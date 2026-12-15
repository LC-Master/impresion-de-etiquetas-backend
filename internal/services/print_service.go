package services

import (
	"context"
	"fmt"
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
	DispatchTCP(ctx context.Context, host string, port int, zpl string) error
}

type printService struct {
	printRepo repository.PrintRepository
	floorRepo repository.FloorRepository
	erp       ERPLiveService
	zpl       ZPLBuilder
}

func NewPrintService(
	printRepo repository.PrintRepository,
	floorRepo repository.FloorRepository,
	erp ERPLiveService,
	zpl ZPLBuilder,
) PrintService {
	return &printService{
		printRepo: printRepo,
		floorRepo: floorRepo,
		erp:       erp,
		zpl:       zpl,
	}
}

func (s *printService) PreviewBatch(ctx context.Context, scope string, targetID domain.UUID) (*domain.PrintPreviewResponse, error) {
	rows, err := s.fetchBatchRows(ctx, scope, targetID)
	if err != nil {
		return nil, err
	}

	items, err := s.hydrateBatchWithERP(ctx, rows)
	if err != nil {
		return nil, err
	}

	totalLabels := 0
	for _, item := range items {
		totalLabels += item.Quantity
	}

	return &domain.PrintPreviewResponse{
		Scope:                  scope,
		TargetID:               targetID,
		Items:                  items,
		TotalLabels:            totalLabels,
		RequiresCertification:  false,
		PendingCertificationID: make([]domain.UUID, 0),
	}, nil
}

func (s *printService) ExecuteBatch(
	ctx context.Context,
	_ domain.UUID,
	scope string,
	targetID domain.UUID,
	_ string,
	labelSize string,
	_ []domain.UUID,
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

	items, err := s.hydrateBatchWithERP(ctx, rows)
	if err != nil {
		return nil, err
	}

	size := NormalizeLabelSize(labelSize)
	var zplBuilder strings.Builder
	totalLabels := 0
	for _, item := range items {
		totalLabels += item.Quantity
		fallbackBarcode := derefString(item.Barcode)
		fallbackSap := derefString(item.SapCode)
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
	}

	return &domain.PrintExecuteResponse{
		ZPL:            zplBuilder.String(),
		TotalLabels:    totalLabels,
		CertifiedCount: 0,
	}, nil
}

func (s *printService) PrintOnDemand(
	ctx context.Context,
	_ domain.UUID,
	code string,
	quantity int,
	_ string,
	labelSize string,
	_ bool,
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

	size := NormalizeLabelSize(labelSize)
	zpl := s.zpl.BuildFromProductWithSize(live.ProductConsultant, barcodeStr, sapStr, quantity, size)

	return &domain.OnDemandPrintResponse{
		ZPL:           zpl,
		Product:       live.ProductConsultant,
		RecordedStock: 0,
		Certified:     false,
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

func (s *printService) hydrateBatchWithERP(ctx context.Context, rows []domain.BatchPrintItemRow) ([]domain.PrintPreviewItem, error) {
	if len(rows) == 0 {
		return make([]domain.PrintPreviewItem, 0), nil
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

	for _, code := range uniqueCodes {
		if res := results[code]; res.err != nil {
			return nil, fmt.Errorf("no se pudo consultar el producto %s en el ERP: %w", code, res.err)
		}
	}

	previewItems := make([]domain.PrintPreviewItem, 0, len(rows))
	for _, row := range rows {
		code := lookupCodeForRow(row)
		res := results[code]

		var price float64
		var refPrice float64
		var prodPtr *domain.ProductConsultant
		desc := row.Description

		if res.err == nil {
			p := res.live.ProductConsultant
			prodPtr = &p
			price = p.Prices.PriceWithTax
			refPrice = p.Prices.ReferencePrice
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
		}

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
			CurrentPrice:          price,
			CurrentReferencePrice: refPrice,
			RequiresCertification: false,
			Product:               prodPtr,
		})
	}

	return previewItems, nil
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
