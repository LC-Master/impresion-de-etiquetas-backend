package repository

import (
	"context"
	"time"

	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"github.com/uptrace/bun"
)

type PrintRepository interface {
	GetOpenItemsByGondola(ctx context.Context, gondolaID domain.UUID) ([]domain.BatchPrintItemRow, error)
	GetOpenItemsByLevel(ctx context.Context, levelID domain.UUID) ([]domain.BatchPrintItemRow, error)
	SavePrintCertifications(ctx context.Context, certs []domain.PrintCertification) error
}

type printRepository struct {
	db *bun.DB
}

func NewPrintRepository(db *bun.DB) PrintRepository {
	return &printRepository{db: db}
}

func (r *printRepository) GetOpenItemsByGondola(ctx context.Context, gondolaID domain.UUID) ([]domain.BatchPrintItemRow, error) {
	rows := make([]domain.BatchPrintItemRow, 0)
	err := r.db.NewRaw(`
		SELECT
			lli.id AS item_id,
			ll.id AS list_id,
			l.id AS level_id,
			l.name AS level_name,
			l.sort_order AS level_sort_order,
			g.id AS gondola_id,
			g.name AS gondola_name,
			a.id AS aisle_id,
			a.name AS aisle_name,
			lli.barcode AS barcode,
			lli.sap_code AS sap_code,
			lli.description AS description,
			lli.quantity AS quantity,
			lli.sort_order AS item_sort_order,
			lli.created_at AS created_at
		FROM label_list_items AS lli
		INNER JOIN label_lists AS ll ON ll.id = lli.list_id
		INNER JOIN levels AS l ON l.id = ll.level_id AND l.gondola_id = ll.gondola_id
		INNER JOIN gondolas AS g ON g.id = l.gondola_id AND g.aisle_id = ll.aisle_id
		INNER JOIN aisles AS a ON a.id = g.aisle_id
		WHERE g.id = ?
		  AND ll.status = 'open'
		  AND l.is_active = 1
		  AND g.is_active = 1
		  AND a.is_active = 1
		ORDER BY l.sort_order ASC, lli.sort_order ASC, lli.created_at ASC
	`, gondolaID).Scan(ctx, &rows)
	return rows, err
}

func (r *printRepository) GetOpenItemsByLevel(ctx context.Context, levelID domain.UUID) ([]domain.BatchPrintItemRow, error) {
	rows := make([]domain.BatchPrintItemRow, 0)
	err := r.db.NewRaw(`
		SELECT
			lli.id AS item_id,
			ll.id AS list_id,
			l.id AS level_id,
			l.name AS level_name,
			l.sort_order AS level_sort_order,
			g.id AS gondola_id,
			g.name AS gondola_name,
			a.id AS aisle_id,
			a.name AS aisle_name,
			lli.barcode AS barcode,
			lli.sap_code AS sap_code,
			lli.description AS description,
			lli.quantity AS quantity,
			lli.sort_order AS item_sort_order,
			lli.created_at AS created_at
		FROM label_list_items AS lli
		INNER JOIN label_lists AS ll ON ll.id = lli.list_id
		INNER JOIN levels AS l ON l.id = ll.level_id AND l.gondola_id = ll.gondola_id
		INNER JOIN gondolas AS g ON g.id = l.gondola_id AND g.aisle_id = ll.aisle_id
		INNER JOIN aisles AS a ON a.id = g.aisle_id
		WHERE l.id = ?
		  AND ll.status = 'open'
		  AND l.is_active = 1
		  AND g.is_active = 1
		  AND a.is_active = 1
		ORDER BY l.sort_order ASC, lli.sort_order ASC, lli.created_at ASC
	`, levelID).Scan(ctx, &rows)
	return rows, err
}

func (r *printRepository) SavePrintCertifications(ctx context.Context, certs []domain.PrintCertification) error {
	if len(certs) == 0 {
		return nil
	}
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		now := time.Now().UTC()
		for i := range certs {
			if certs[i].ID.IsZero() {
				certs[i].ID = domain.NewUUID()
			}
			if certs[i].CreatedAt.IsZero() {
				certs[i].CreatedAt = now
			}
			if _, err := tx.NewInsert().Model(&certs[i]).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}
