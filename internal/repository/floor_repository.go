package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"github.com/uptrace/bun"
)

type FloorRepository interface {
	ListAisles(ctx context.Context) ([]domain.Aisle, error)
	GetAisleByID(ctx context.Context, id domain.UUID) (*domain.Aisle, error)
	CreateAisle(ctx context.Context, aisle *domain.Aisle) error
	UpdateAisle(ctx context.Context, aisle *domain.Aisle) error
	DeleteAisle(ctx context.Context, id domain.UUID) error
	ReorderAisles(ctx context.Context, entries []domain.ReorderEntry) error

	ListGondolasByAisle(ctx context.Context, aisleID domain.UUID) ([]domain.Gondola, error)
	GetGondolaByID(ctx context.Context, id domain.UUID) (*domain.Gondola, error)
	CreateGondola(ctx context.Context, gondola *domain.Gondola) error
	UpdateGondola(ctx context.Context, gondola *domain.Gondola) error
	DeleteGondola(ctx context.Context, id domain.UUID) error
	ReorderGondolas(ctx context.Context, aisleID *domain.UUID, entries []domain.ReorderEntry) error

	ListLevelsByGondola(ctx context.Context, gondolaID domain.UUID) ([]domain.Level, error)
	GetLevelByID(ctx context.Context, id domain.UUID) (*domain.Level, error)
	GetLevelHierarchy(ctx context.Context, levelID domain.UUID) (*domain.LevelHierarchy, error)
	CreateLevel(ctx context.Context, level *domain.Level) error
	UpdateLevel(ctx context.Context, level *domain.Level) error
	DeleteLevel(ctx context.Context, id domain.UUID) error
	ReorderLevels(ctx context.Context, gondolaID *domain.UUID, entries []domain.ReorderEntry) error

	GetOrCreateOpenListByLevel(ctx context.Context, levelID domain.UUID, userID *domain.UUID) (*domain.LabelList, error)
	GetListByID(ctx context.Context, listID domain.UUID) (*domain.LabelList, error)
	AddItemToList(ctx context.Context, item *domain.LabelListItem) error
	UpdateListItemQuantity(ctx context.Context, listID, itemID domain.UUID, quantity int) (*domain.LabelListItem, error)
	DeleteListItem(ctx context.Context, listID, itemID domain.UUID) error
	ReorderListItems(ctx context.Context, listID domain.UUID, entries []domain.ReorderEntry) error
}

type floorRepository struct {
	db *bun.DB
}

func NewFloorRepository(db *bun.DB) FloorRepository {
	return &floorRepository{db: db}
}

func (r *floorRepository) ListAisles(ctx context.Context) ([]domain.Aisle, error) {
	aisles := make([]domain.Aisle, 0)
	err := r.db.NewSelect().
		Model(&aisles).
		Where("a.is_active = 1").
		OrderExpr("a.sort_order ASC, a.created_at ASC").
		Scan(ctx)
	return aisles, err
}

func (r *floorRepository) GetAisleByID(ctx context.Context, id domain.UUID) (*domain.Aisle, error) {
	aisle := new(domain.Aisle)
	err := r.db.NewSelect().
		Model(aisle).
		Where("a.id = ?", id).
		Where("a.is_active = 1").
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return aisle, nil
}

func (r *floorRepository) CreateAisle(ctx context.Context, aisle *domain.Aisle) error {
	if aisle.ID.IsZero() {
		aisle.ID = domain.NewUUID()
	}
	if aisle.SortOrder <= 0 {
		var maxOrder int
		err := r.db.NewRaw("SELECT ISNULL(MAX(sort_order), 0) FROM aisles WHERE is_active = 1").Scan(ctx, &maxOrder)
		if err != nil {
			return err
		}
		aisle.SortOrder = maxOrder + 1
	}
	aisle.IsActive = true
	if aisle.CreatedAt.IsZero() {
		aisle.CreatedAt = time.Now().UTC()
	}
	_, err := r.db.NewInsert().Model(aisle).Exec(ctx)
	return err
}

func (r *floorRepository) UpdateAisle(ctx context.Context, aisle *domain.Aisle) error {
	res, err := r.db.NewUpdate().
		Model(aisle).
		Column("name", "sort_order", "is_active").
		Where("id = ?", aisle.ID).
		Exec(ctx)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *floorRepository) DeleteAisle(ctx context.Context, id domain.UUID) error {
	var childCount int
	if err := r.db.NewRaw(
		"SELECT (SELECT COUNT(1) FROM gondolas WHERE aisle_id = ?) + (SELECT COUNT(1) FROM label_lists WHERE aisle_id = ?)",
		id, id,
	).Scan(ctx, &childCount); err != nil {
		return err
	}
	if childCount > 0 {
		res, err := r.db.NewUpdate().
			Model((*domain.Aisle)(nil)).
			Set("is_active = 0").
			Where("id = ?", id).
			Where("is_active = 1").
			Exec(ctx)
		if err != nil {
			return err
		}
		rows, _ := res.RowsAffected()
		if rows == 0 {
			return domain.ErrNotFound
		}
		return nil
	}
	res, err := r.db.NewDelete().
		Model((*domain.Aisle)(nil)).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *floorRepository) ReorderAisles(ctx context.Context, entries []domain.ReorderEntry) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		for _, entry := range entries {
			res, err := tx.NewUpdate().
				Model((*domain.Aisle)(nil)).
				Set("sort_order = ?", entry.SortOrder).
				Where("id = ?", entry.ID).
				Where("is_active = 1").
				Exec(ctx)
			if err != nil {
				return err
			}
			rows, _ := res.RowsAffected()
			if rows == 0 {
				return domain.ErrNotFound
			}
		}
		return nil
	})
}

func (r *floorRepository) ListGondolasByAisle(ctx context.Context, aisleID domain.UUID) ([]domain.Gondola, error) {
	gondolas := make([]domain.Gondola, 0)
	err := r.db.NewSelect().
		Model(&gondolas).
		Join("INNER JOIN aisles AS a ON a.id = g.aisle_id").
		Where("g.aisle_id = ?", aisleID).
		Where("g.is_active = 1").
		Where("a.is_active = 1").
		OrderExpr("g.sort_order ASC, g.created_at ASC").
		Scan(ctx)
	return gondolas, err
}

func (r *floorRepository) GetGondolaByID(ctx context.Context, id domain.UUID) (*domain.Gondola, error) {
	gondola := new(domain.Gondola)
	err := r.db.NewSelect().
		Model(gondola).
		Join("INNER JOIN aisles AS a ON a.id = g.aisle_id").
		Where("g.id = ?", id).
		Where("g.is_active = 1").
		Where("a.is_active = 1").
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return gondola, nil
}

func (r *floorRepository) CreateGondola(ctx context.Context, gondola *domain.Gondola) error {
	if _, err := r.GetAisleByID(ctx, gondola.AisleID); err != nil {
		return domain.ErrHierarchyMismatch
	}
	if gondola.ID.IsZero() {
		gondola.ID = domain.NewUUID()
	}
	if gondola.SortOrder <= 0 {
		var maxOrder int
		err := r.db.NewRaw(
			"SELECT ISNULL(MAX(sort_order), 0) FROM gondolas WHERE aisle_id = ? AND is_active = 1",
			gondola.AisleID,
		).Scan(ctx, &maxOrder)
		if err != nil {
			return err
		}
		gondola.SortOrder = maxOrder + 1
	}
	gondola.IsActive = true
	if gondola.CreatedAt.IsZero() {
		gondola.CreatedAt = time.Now().UTC()
	}
	_, err := r.db.NewInsert().Model(gondola).Exec(ctx)
	return err
}

func (r *floorRepository) UpdateGondola(ctx context.Context, gondola *domain.Gondola) error {
	existing, err := r.GetGondolaByID(ctx, gondola.ID)
	if err != nil {
		return err
	}
	if !gondola.AisleID.IsZero() && gondola.AisleID != existing.AisleID {
		if _, err := r.GetAisleByID(ctx, gondola.AisleID); err != nil {
			return domain.ErrHierarchyMismatch
		}
	} else {
		gondola.AisleID = existing.AisleID
	}
	res, err := r.db.NewUpdate().
		Model(gondola).
		Column("aisle_id", "name", "sort_order", "is_active").
		Where("id = ?", gondola.ID).
		Exec(ctx)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *floorRepository) DeleteGondola(ctx context.Context, id domain.UUID) error {
	var childCount int
	if err := r.db.NewRaw(
		"SELECT (SELECT COUNT(1) FROM levels WHERE gondola_id = ?) + (SELECT COUNT(1) FROM label_lists WHERE gondola_id = ?)",
		id, id,
	).Scan(ctx, &childCount); err != nil {
		return err
	}
	if childCount > 0 {
		res, err := r.db.NewUpdate().
			Model((*domain.Gondola)(nil)).
			Set("is_active = 0").
			Where("id = ?", id).
			Where("is_active = 1").
			Exec(ctx)
		if err != nil {
			return err
		}
		rows, _ := res.RowsAffected()
		if rows == 0 {
			return domain.ErrNotFound
		}
		return nil
	}
	res, err := r.db.NewDelete().
		Model((*domain.Gondola)(nil)).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *floorRepository) ReorderGondolas(ctx context.Context, aisleID *domain.UUID, entries []domain.ReorderEntry) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		for _, entry := range entries {
			q := tx.NewUpdate().
				Model((*domain.Gondola)(nil)).
				Set("sort_order = ?", entry.SortOrder).
				Where("id = ?", entry.ID).
				Where("is_active = 1")
			if aisleID != nil && !aisleID.IsZero() {
				q = q.Where("aisle_id = ?", *aisleID)
			}
			res, err := q.Exec(ctx)
			if err != nil {
				return err
			}
			rows, _ := res.RowsAffected()
			if rows == 0 {
				if aisleID != nil && !aisleID.IsZero() {
					return domain.ErrHierarchyMismatch
				}
				return domain.ErrNotFound
			}
		}
		return nil
	})
}

func (r *floorRepository) ListLevelsByGondola(ctx context.Context, gondolaID domain.UUID) ([]domain.Level, error) {
	levels := make([]domain.Level, 0)
	err := r.db.NewSelect().
		Model(&levels).
		Join("INNER JOIN gondolas AS g ON g.id = l.gondola_id").
		Join("INNER JOIN aisles AS a ON a.id = g.aisle_id").
		Where("l.gondola_id = ?", gondolaID).
		Where("l.is_active = 1").
		Where("g.is_active = 1").
		Where("a.is_active = 1").
		OrderExpr("l.sort_order ASC, l.created_at ASC").
		Scan(ctx)
	return levels, err
}

func (r *floorRepository) GetLevelByID(ctx context.Context, id domain.UUID) (*domain.Level, error) {
	level := new(domain.Level)
	err := r.db.NewSelect().
		Model(level).
		Join("INNER JOIN gondolas AS g ON g.id = l.gondola_id").
		Join("INNER JOIN aisles AS a ON a.id = g.aisle_id").
		Where("l.id = ?", id).
		Where("l.is_active = 1").
		Where("g.is_active = 1").
		Where("a.is_active = 1").
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return level, nil
}

func (r *floorRepository) GetLevelHierarchy(ctx context.Context, levelID domain.UUID) (*domain.LevelHierarchy, error) {
	var h domain.LevelHierarchy
	err := r.db.NewRaw(`
		SELECT
			l.id AS level_id,
			l.name AS level_name,
			l.sort_order AS level_sort_order,
			g.id AS gondola_id,
			g.name AS gondola_name,
			a.id AS aisle_id,
			a.name AS aisle_name
		FROM levels AS l
		INNER JOIN gondolas AS g ON g.id = l.gondola_id
		INNER JOIN aisles AS a ON a.id = g.aisle_id
		WHERE l.id = ?
		  AND l.is_active = 1
		  AND g.is_active = 1
		  AND a.is_active = 1
	`, levelID).Scan(ctx, &h)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrHierarchyMismatch
		}
		return nil, err
	}
	return &h, nil
}

func (r *floorRepository) CreateLevel(ctx context.Context, level *domain.Level) error {
	if _, err := r.GetGondolaByID(ctx, level.GondolaID); err != nil {
		return domain.ErrHierarchyMismatch
	}
	if level.ID.IsZero() {
		level.ID = domain.NewUUID()
	}
	if level.SortOrder <= 0 {
		var maxOrder int
		err := r.db.NewRaw(
			"SELECT ISNULL(MAX(sort_order), 0) FROM levels WHERE gondola_id = ? AND is_active = 1",
			level.GondolaID,
		).Scan(ctx, &maxOrder)
		if err != nil {
			return err
		}
		level.SortOrder = maxOrder + 1
	}
	level.IsActive = true
	if level.CreatedAt.IsZero() {
		level.CreatedAt = time.Now().UTC()
	}
	_, err := r.db.NewInsert().Model(level).Exec(ctx)
	return err
}

func (r *floorRepository) UpdateLevel(ctx context.Context, level *domain.Level) error {
	existing, err := r.GetLevelByID(ctx, level.ID)
	if err != nil {
		return err
	}
	if !level.GondolaID.IsZero() && level.GondolaID != existing.GondolaID {
		if _, err := r.GetGondolaByID(ctx, level.GondolaID); err != nil {
			return domain.ErrHierarchyMismatch
		}
	} else {
		level.GondolaID = existing.GondolaID
	}
	res, err := r.db.NewUpdate().
		Model(level).
		Column("gondola_id", "name", "sort_order", "is_active").
		Where("id = ?", level.ID).
		Exec(ctx)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *floorRepository) DeleteLevel(ctx context.Context, id domain.UUID) error {
	var childCount int
	if err := r.db.NewRaw(
		"SELECT COUNT(1) FROM label_lists WHERE level_id = ?",
		id,
	).Scan(ctx, &childCount); err != nil {
		return err
	}
	if childCount > 0 {
		res, err := r.db.NewUpdate().
			Model((*domain.Level)(nil)).
			Set("is_active = 0").
			Where("id = ?", id).
			Where("is_active = 1").
			Exec(ctx)
		if err != nil {
			return err
		}
		rows, _ := res.RowsAffected()
		if rows == 0 {
			return domain.ErrNotFound
		}
		return nil
	}
	res, err := r.db.NewDelete().
		Model((*domain.Level)(nil)).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *floorRepository) ReorderLevels(ctx context.Context, gondolaID *domain.UUID, entries []domain.ReorderEntry) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		for _, entry := range entries {
			q := tx.NewUpdate().
				Model((*domain.Level)(nil)).
				Set("sort_order = ?", entry.SortOrder).
				Where("id = ?", entry.ID).
				Where("is_active = 1")
			if gondolaID != nil && !gondolaID.IsZero() {
				q = q.Where("gondola_id = ?", *gondolaID)
			}
			res, err := q.Exec(ctx)
			if err != nil {
				return err
			}
			rows, _ := res.RowsAffected()
			if rows == 0 {
				if gondolaID != nil && !gondolaID.IsZero() {
					return domain.ErrHierarchyMismatch
				}
				return domain.ErrNotFound
			}
		}
		return nil
	})
}

func (r *floorRepository) GetOrCreateOpenListByLevel(ctx context.Context, levelID domain.UUID, userID *domain.UUID) (*domain.LabelList, error) {
	hierarchy, err := r.GetLevelHierarchy(ctx, levelID)
	if err != nil {
		return nil, err
	}

	list := new(domain.LabelList)
	err = r.db.NewSelect().
		Model(list).
		Where("ll.level_id = ?", hierarchy.LevelID).
		Where("ll.gondola_id = ?", hierarchy.GondolaID).
		Where("ll.aisle_id = ?", hierarchy.AisleID).
		Where("ll.status = 'open'").
		Scan(ctx)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		now := time.Now().UTC()
		list = &domain.LabelList{
			ID:        domain.NewUUID(),
			AisleID:   hierarchy.AisleID,
			GondolaID: hierarchy.GondolaID,
			LevelID:   hierarchy.LevelID,
			UserID:    userID,
			Status:    "open",
			CreatedAt: now,
			UpdatedAt: now,
			Items:     make([]domain.LabelListItem, 0),
		}
		if _, insertErr := r.db.NewInsert().Model(list).Exec(ctx); insertErr != nil {
			retryList := new(domain.LabelList)
			retryErr := r.db.NewSelect().
				Model(retryList).
				Where("ll.level_id = ?", hierarchy.LevelID).
				Where("ll.status = 'open'").
				Scan(ctx)
			if retryErr != nil {
				return nil, insertErr
			}
			list = retryList
		}
	}

	items := make([]domain.LabelListItem, 0)
	if err := r.db.NewSelect().
		Model(&items).
		Where("lli.list_id = ?", list.ID).
		OrderExpr("lli.sort_order ASC, lli.created_at ASC").
		Scan(ctx); err != nil {
		return nil, err
	}
	list.Items = items
	return list, nil
}

func (r *floorRepository) GetListByID(ctx context.Context, listID domain.UUID) (*domain.LabelList, error) {
	list := new(domain.LabelList)
	err := r.db.NewSelect().
		Model(list).
		Join("INNER JOIN levels AS l ON l.id = ll.level_id AND l.gondola_id = ll.gondola_id").
		Join("INNER JOIN gondolas AS g ON g.id = ll.gondola_id AND g.aisle_id = ll.aisle_id").
		Join("INNER JOIN aisles AS a ON a.id = ll.aisle_id").
		Where("ll.id = ?", listID).
		Where("l.is_active = 1 AND g.is_active = 1 AND a.is_active = 1").
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	items := make([]domain.LabelListItem, 0)
	if err := r.db.NewSelect().
		Model(&items).
		Where("lli.list_id = ?", list.ID).
		OrderExpr("lli.sort_order ASC, lli.created_at ASC").
		Scan(ctx); err != nil {
		return nil, err
	}
	list.Items = items
	return list, nil
}

func (r *floorRepository) AddItemToList(ctx context.Context, item *domain.LabelListItem) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if item.ID.IsZero() {
			item.ID = domain.NewUUID()
		}
		if item.SortOrder <= 0 {
			var maxOrder int
			if err := tx.NewRaw(
				"SELECT ISNULL(MAX(sort_order), 0) FROM label_list_items WHERE list_id = ?",
				item.ListID,
			).Scan(ctx, &maxOrder); err != nil {
				return err
			}
			item.SortOrder = maxOrder + 1
		}
		if item.CreatedAt.IsZero() {
			item.CreatedAt = time.Now().UTC()
		}
		if _, err := tx.NewInsert().Model(item).Exec(ctx); err != nil {
			return err
		}
		_, err := tx.NewUpdate().
			Model((*domain.LabelList)(nil)).
			Set("updated_at = ?", time.Now().UTC()).
			Where("id = ?", item.ListID).
			Exec(ctx)
		return err
	})
}

func (r *floorRepository) UpdateListItemQuantity(ctx context.Context, listID, itemID domain.UUID, quantity int) (*domain.LabelListItem, error) {
	if _, err := r.GetListByID(ctx, listID); err != nil {
		return nil, err
	}
	res, err := r.db.NewUpdate().
		Model((*domain.LabelListItem)(nil)).
		Set("quantity = ?", quantity).
		Where("id = ?", itemID).
		Where("list_id = ?", listID).
		Exec(ctx)
	if err != nil {
		return nil, err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return nil, domain.ErrNotFound
	}
	_, _ = r.db.NewUpdate().
		Model((*domain.LabelList)(nil)).
		Set("updated_at = ?", time.Now().UTC()).
		Where("id = ?", listID).
		Exec(ctx)

	item := new(domain.LabelListItem)
	if err := r.db.NewSelect().
		Model(item).
		Where("lli.id = ?", itemID).
		Where("lli.list_id = ?", listID).
		Scan(ctx); err != nil {
		return nil, err
	}
	return item, nil
}

func (r *floorRepository) DeleteListItem(ctx context.Context, listID, itemID domain.UUID) error {
	if _, err := r.GetListByID(ctx, listID); err != nil {
		return err
	}
	res, err := r.db.NewDelete().
		Model((*domain.LabelListItem)(nil)).
		Where("id = ?", itemID).
		Where("list_id = ?", listID).
		Exec(ctx)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return domain.ErrNotFound
	}
	_, _ = r.db.NewUpdate().
		Model((*domain.LabelList)(nil)).
		Set("updated_at = ?", time.Now().UTC()).
		Where("id = ?", listID).
		Exec(ctx)
	return nil
}

func (r *floorRepository) ReorderListItems(ctx context.Context, listID domain.UUID, entries []domain.ReorderEntry) error {
	if _, err := r.GetListByID(ctx, listID); err != nil {
		return err
	}
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		for _, entry := range entries {
			res, err := tx.NewUpdate().
				Model((*domain.LabelListItem)(nil)).
				Set("sort_order = ?", entry.SortOrder).
				Where("id = ?", entry.ID).
				Where("list_id = ?", listID).
				Exec(ctx)
			if err != nil {
				return err
			}
			rows, _ := res.RowsAffected()
			if rows == 0 {
				return domain.ErrNotFound
			}
		}
		_, err := tx.NewUpdate().
			Model((*domain.LabelList)(nil)).
			Set("updated_at = ?", time.Now().UTC()).
			Where("id = ?", listID).
			Exec(ctx)
		return err
	})
}
