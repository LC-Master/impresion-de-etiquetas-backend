package services

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"github.com/lc-Master/impresion-etiquetas/internal/repository"
)

type FloorService interface {
	ListAisles(ctx context.Context) ([]domain.Aisle, error)
	CreateAisle(ctx context.Context, name string, sortOrder int) (*domain.Aisle, error)
	UpdateAisle(ctx context.Context, id domain.UUID, name string, sortOrder *int, isActive *bool) (*domain.Aisle, error)
	DeleteAisle(ctx context.Context, id domain.UUID) error
	ReorderAisles(ctx context.Context, entries []domain.ReorderEntry) error

	ListGondolasByAisle(ctx context.Context, aisleID domain.UUID) ([]domain.Gondola, error)
	CreateGondola(ctx context.Context, aisleID domain.UUID, name string, sortOrder int) (*domain.Gondola, error)
	UpdateGondola(ctx context.Context, id domain.UUID, aisleID *domain.UUID, name string, sortOrder *int, isActive *bool) (*domain.Gondola, error)
	DeleteGondola(ctx context.Context, id domain.UUID) error
	ReorderGondolas(ctx context.Context, aisleID *domain.UUID, entries []domain.ReorderEntry) error

	ListLevelsByGondola(ctx context.Context, gondolaID domain.UUID) ([]domain.Level, error)
	CreateLevel(ctx context.Context, gondolaID domain.UUID, name string, sortOrder int) (*domain.Level, error)
	UpdateLevel(ctx context.Context, id domain.UUID, gondolaID *domain.UUID, name string, sortOrder *int, isActive *bool) (*domain.Level, error)
	DeleteLevel(ctx context.Context, id domain.UUID) error
	ReorderLevels(ctx context.Context, gondolaID *domain.UUID, entries []domain.ReorderEntry) error

	GetOrCreateOpenList(ctx context.Context, levelID domain.UUID, userID domain.UUID) (*domain.LabelList, error)
	AddItemToLevel(ctx context.Context, levelID domain.UUID, userID domain.UUID, barcode, sapCode string, quantity int) (*domain.LabelListItem, error)
	UpdateItemQuantity(ctx context.Context, listID, itemID domain.UUID, quantity int) (*domain.LabelListItem, error)
	DeleteItem(ctx context.Context, listID, itemID domain.UUID) error
	ReorderItems(ctx context.Context, listID domain.UUID, entries []domain.ReorderEntry) error
}

type floorService struct {
	repo repository.FloorRepository
	erp  ERPLiveService
}

func NewFloorService(repo repository.FloorRepository, erp ERPLiveService) FloorService {
	return &floorService{
		repo: repo,
		erp:  erp,
	}
}

func (s *floorService) ListAisles(ctx context.Context) ([]domain.Aisle, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return s.repo.ListAisles(dbCtx)
}

func (s *floorService) CreateAisle(ctx context.Context, name string, sortOrder int) (*domain.Aisle, error) {
	cleanName := strings.TrimSpace(name)
	if cleanName == "" || len(cleanName) > 80 {
		return nil, fmt.Errorf("%w: nombre de pasillo inválido", domain.ErrInvalidInput)
	}
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	aisle := &domain.Aisle{
		Name:      cleanName,
		SortOrder: sortOrder,
		IsActive:  true,
	}
	if err := s.repo.CreateAisle(dbCtx, aisle); err != nil {
		return nil, err
	}
	return aisle, nil
}

func (s *floorService) UpdateAisle(ctx context.Context, id domain.UUID, name string, sortOrder *int, isActive *bool) (*domain.Aisle, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	aisle, err := s.repo.GetAisleByID(dbCtx, id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(name) != "" {
		clean := strings.TrimSpace(name)
		if len(clean) > 80 {
			return nil, fmt.Errorf("%w: nombre de pasillo excede 80 caracteres", domain.ErrInvalidInput)
		}
		aisle.Name = clean
	}
	if sortOrder != nil {
		aisle.SortOrder = *sortOrder
	}
	if isActive != nil {
		aisle.IsActive = *isActive
	}
	if err := s.repo.UpdateAisle(dbCtx, aisle); err != nil {
		return nil, err
	}
	return aisle, nil
}

func (s *floorService) DeleteAisle(ctx context.Context, id domain.UUID) error {
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return s.repo.DeleteAisle(dbCtx, id)
}

func (s *floorService) ReorderAisles(ctx context.Context, entries []domain.ReorderEntry) error {
	if err := validateReorderEntries(entries); err != nil {
		return err
	}
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return s.repo.ReorderAisles(dbCtx, entries)
}

func (s *floorService) ListGondolasByAisle(ctx context.Context, aisleID domain.UUID) ([]domain.Gondola, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if _, err := s.repo.GetAisleByID(dbCtx, aisleID); err != nil {
		return nil, err
	}
	return s.repo.ListGondolasByAisle(dbCtx, aisleID)
}

func (s *floorService) CreateGondola(ctx context.Context, aisleID domain.UUID, name string, sortOrder int) (*domain.Gondola, error) {
	cleanName := strings.TrimSpace(name)
	if aisleID.IsZero() || cleanName == "" || len(cleanName) > 80 {
		return nil, fmt.Errorf("%w: datos de góndola inválidos", domain.ErrInvalidInput)
	}
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	gondola := &domain.Gondola{
		AisleID:   aisleID,
		Name:      cleanName,
		SortOrder: sortOrder,
		IsActive:  true,
	}
	if err := s.repo.CreateGondola(dbCtx, gondola); err != nil {
		return nil, err
	}
	return gondola, nil
}

func (s *floorService) UpdateGondola(ctx context.Context, id domain.UUID, aisleID *domain.UUID, name string, sortOrder *int, isActive *bool) (*domain.Gondola, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	gondola, err := s.repo.GetGondolaByID(dbCtx, id)
	if err != nil {
		return nil, err
	}
	if aisleID != nil && !aisleID.IsZero() {
		gondola.AisleID = *aisleID
	}
	if strings.TrimSpace(name) != "" {
		clean := strings.TrimSpace(name)
		if len(clean) > 80 {
			return nil, fmt.Errorf("%w: nombre de góndola excede 80 caracteres", domain.ErrInvalidInput)
		}
		gondola.Name = clean
	}
	if sortOrder != nil {
		gondola.SortOrder = *sortOrder
	}
	if isActive != nil {
		gondola.IsActive = *isActive
	}
	if err := s.repo.UpdateGondola(dbCtx, gondola); err != nil {
		return nil, err
	}
	return gondola, nil
}

func (s *floorService) DeleteGondola(ctx context.Context, id domain.UUID) error {
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return s.repo.DeleteGondola(dbCtx, id)
}

func (s *floorService) ReorderGondolas(ctx context.Context, aisleID *domain.UUID, entries []domain.ReorderEntry) error {
	if err := validateReorderEntries(entries); err != nil {
		return err
	}
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return s.repo.ReorderGondolas(dbCtx, aisleID, entries)
}

func (s *floorService) ListLevelsByGondola(ctx context.Context, gondolaID domain.UUID) ([]domain.Level, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if _, err := s.repo.GetGondolaByID(dbCtx, gondolaID); err != nil {
		return nil, err
	}
	return s.repo.ListLevelsByGondola(dbCtx, gondolaID)
}

func (s *floorService) CreateLevel(ctx context.Context, gondolaID domain.UUID, name string, sortOrder int) (*domain.Level, error) {
	cleanName := strings.TrimSpace(name)
	if gondolaID.IsZero() || cleanName == "" || len(cleanName) > 80 {
		return nil, fmt.Errorf("%w: datos de nivel inválidos", domain.ErrInvalidInput)
	}
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	level := &domain.Level{
		GondolaID: gondolaID,
		Name:      cleanName,
		SortOrder: sortOrder,
		IsActive:  true,
	}
	if err := s.repo.CreateLevel(dbCtx, level); err != nil {
		return nil, err
	}
	return level, nil
}

func (s *floorService) UpdateLevel(ctx context.Context, id domain.UUID, gondolaID *domain.UUID, name string, sortOrder *int, isActive *bool) (*domain.Level, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	level, err := s.repo.GetLevelByID(dbCtx, id)
	if err != nil {
		return nil, err
	}
	if gondolaID != nil && !gondolaID.IsZero() {
		level.GondolaID = *gondolaID
	}
	if strings.TrimSpace(name) != "" {
		clean := strings.TrimSpace(name)
		if len(clean) > 80 {
			return nil, fmt.Errorf("%w: nombre de nivel excede 80 caracteres", domain.ErrInvalidInput)
		}
		level.Name = clean
	}
	if sortOrder != nil {
		level.SortOrder = *sortOrder
	}
	if isActive != nil {
		level.IsActive = *isActive
	}
	if err := s.repo.UpdateLevel(dbCtx, level); err != nil {
		return nil, err
	}
	return level, nil
}

func (s *floorService) DeleteLevel(ctx context.Context, id domain.UUID) error {
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return s.repo.DeleteLevel(dbCtx, id)
}

func (s *floorService) ReorderLevels(ctx context.Context, gondolaID *domain.UUID, entries []domain.ReorderEntry) error {
	if err := validateReorderEntries(entries); err != nil {
		return err
	}
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return s.repo.ReorderLevels(dbCtx, gondolaID, entries)
}

func (s *floorService) GetOrCreateOpenList(ctx context.Context, levelID domain.UUID, userID domain.UUID) (*domain.LabelList, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var uid *domain.UUID
	if !userID.IsZero() {
		u := userID
		uid = &u
	}
	return s.repo.GetOrCreateOpenListByLevel(dbCtx, levelID, uid)
}

func (s *floorService) AddItemToLevel(ctx context.Context, levelID domain.UUID, userID domain.UUID, barcode, sapCode string, quantity int) (*domain.LabelListItem, error) {
	cleanBarcode := strings.TrimSpace(barcode)
	cleanSap := strings.TrimSpace(sapCode)
	if cleanBarcode == "" && cleanSap == "" {
		return nil, fmt.Errorf("%w: se requiere barcode o sap_code", domain.ErrInvalidInput)
	}
	if quantity <= 0 {
		quantity = 1
	}

	lookupCode := cleanBarcode
	if lookupCode == "" {
		lookupCode = cleanSap
	}

	erpCtx, erpCancel := context.WithTimeout(ctx, 15*time.Second)
	defer erpCancel()

	live, err := s.erp.GetProductLive(erpCtx, lookupCode)
	if err != nil && cleanBarcode != "" && cleanSap != "" && lookupCode != cleanSap {
		live, err = s.erp.GetProductLive(erpCtx, cleanSap)
	}
	if err != nil {
		return nil, fmt.Errorf("no se pudo consultar el producto en ERP: %w", err)
	}

	resolvedBarcode := cleanBarcode
	if live.BarCode > 0 {
		resolvedBarcode = strconv.FormatInt(live.BarCode, 10)
	}
	resolvedSap := cleanSap
	if live.ArticleCode > 0 {
		resolvedSap = strconv.FormatInt(live.ArticleCode, 10)
	}
	if resolvedBarcode == "" && resolvedSap == "" {
		return nil, fmt.Errorf("%w: el ERP no devolvió barcode ni código SAP válido", domain.ErrInvalidInput)
	}

	description := strings.TrimSpace(live.Description)
	if description == "" {
		description = "PRODUCTO " + lookupCode
	}
	if len(description) > 255 {
		description = description[:255]
	}

	dbCtx, dbCancel := context.WithTimeout(ctx, 10*time.Second)
	defer dbCancel()

	var uid *domain.UUID
	if !userID.IsZero() {
		u := userID
		uid = &u
	}
	list, err := s.repo.GetOrCreateOpenListByLevel(dbCtx, levelID, uid)
	if err != nil {
		return nil, err
	}

	item := &domain.LabelListItem{
		ListID:      list.ID,
		Barcode:     stringPtrOrNil(resolvedBarcode, 50),
		SapCode:     stringPtrOrNil(resolvedSap, 50),
		Description: description,
		Quantity:    quantity,
	}
	if err := s.repo.AddItemToList(dbCtx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *floorService) UpdateItemQuantity(ctx context.Context, listID, itemID domain.UUID, quantity int) (*domain.LabelListItem, error) {
	if quantity <= 0 {
		return nil, fmt.Errorf("%w: la cantidad debe ser mayor a 0", domain.ErrInvalidInput)
	}
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return s.repo.UpdateListItemQuantity(dbCtx, listID, itemID, quantity)
}

func (s *floorService) DeleteItem(ctx context.Context, listID, itemID domain.UUID) error {
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return s.repo.DeleteListItem(dbCtx, listID, itemID)
}

func (s *floorService) ReorderItems(ctx context.Context, listID domain.UUID, entries []domain.ReorderEntry) error {
	if err := validateReorderEntries(entries); err != nil {
		return err
	}
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return s.repo.ReorderListItems(dbCtx, listID, entries)
}

func validateReorderEntries(entries []domain.ReorderEntry) error {
	if len(entries) == 0 {
		return fmt.Errorf("%w: la lista de reordenamiento no puede estar vacía", domain.ErrInvalidInput)
	}
	seen := make(map[domain.UUID]struct{}, len(entries))
	for _, entry := range entries {
		if entry.ID.IsZero() {
			return fmt.Errorf("%w: id inválido en reordenamiento", domain.ErrInvalidInput)
		}
		if _, dup := seen[entry.ID]; dup {
			return fmt.Errorf("%w: ids duplicados en reordenamiento", domain.ErrInvalidInput)
		}
		seen[entry.ID] = struct{}{}
	}
	return nil
}

func stringPtrOrNil(v string, maxLen int) *string {
	clean := strings.TrimSpace(v)
	if clean == "" {
		return nil
	}
	if maxLen > 0 && len(clean) > maxLen {
		clean = clean[:maxLen]
	}
	return &clean
}
