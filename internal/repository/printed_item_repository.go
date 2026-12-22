package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"github.com/uptrace/bun"
)

type PrintedItemRepository interface {
	ListAllPrintedItems(ctx context.Context) ([]domain.PrintedItem, error)
	FindPrintedItemByCode(ctx context.Context, sapCode, eanCode string) (*domain.PrintedItem, error)
	UpsertPrintedItems(ctx context.Context, items []domain.PrintedItemUpsertInput) error
	GetPrintSettings(ctx context.Context) (*domain.PrintSettings, error)
	UpdatePrintSettings(ctx context.Context, settings domain.PrintSettings) (*domain.PrintSettings, error)
	ReplaceOpenAlerts(ctx context.Context, runID domain.UUID, alerts []domain.PriceAlert) error
	ListAlerts(ctx context.Context, alertType string, status string) ([]domain.PriceAlert, error)
	GetAlertSummary(ctx context.Context) (*domain.PriceAlertSummary, error)
	ResolveAlertsByCodes(ctx context.Context, sapCodes []string, eanCodes []string) error
}

type printedItemRepository struct {
	db *bun.DB
}

func NewPrintedItemRepository(db *bun.DB) PrintedItemRepository {
	return &printedItemRepository{db: db}
}

func (r *printedItemRepository) ListAllPrintedItems(ctx context.Context) ([]domain.PrintedItem, error) {
	items := make([]domain.PrintedItem, 0)
	err := r.db.NewSelect().
		Model(&items).
		OrderExpr("printed_at DESC").
		Scan(ctx)
	return items, err
}

func (r *printedItemRepository) FindPrintedItemByCode(ctx context.Context, sapCode, eanCode string) (*domain.PrintedItem, error) {
	cleanSap := strings.TrimSpace(sapCode)
	cleanEan := strings.TrimSpace(eanCode)

	if cleanSap != "" {
		item := new(domain.PrintedItem)
		err := r.db.NewSelect().
			Model(item).
			Where("sap_code = ?", cleanSap).
			OrderExpr("printed_at DESC").
			Limit(1).
			Scan(ctx)
		if err == nil {
			return item, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}

	if cleanEan != "" {
		item := new(domain.PrintedItem)
		err := r.db.NewSelect().
			Model(item).
			Where("ean_code = ?", cleanEan).
			OrderExpr("printed_at DESC").
			Limit(1).
			Scan(ctx)
		if err == nil {
			return item, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}

	return nil, domain.ErrNotFound
}

func (r *printedItemRepository) UpsertPrintedItems(ctx context.Context, items []domain.PrintedItemUpsertInput) error {
	deduped := deduplicateUpsertInputs(items)
	if len(deduped) == 0 {
		return nil
	}

	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		now := time.Now().UTC()
		for _, in := range deduped {
			cleanSap := strings.TrimSpace(in.SapCode)
			cleanEan := strings.TrimSpace(in.EanCode)
			cleanDesc := strings.TrimSpace(in.Description)
			if cleanSap == "" && cleanEan == "" {
				continue
			}

			printedAt := in.PrintedAt
			if printedAt.IsZero() {
				printedAt = now
			}

			var existingID domain.UUID
			found := false

			if cleanSap != "" {
				err := tx.NewRaw(`SELECT TOP 1 id FROM dbo.printed_items WHERE sap_code = ?`, cleanSap).Scan(ctx, &existingID)
				if err == nil {
					found = true
				} else if !errors.Is(err, sql.ErrNoRows) {
					return err
				}
			}

			if !found && cleanEan != "" {
				var err error
				if cleanSap != "" {
					err = tx.NewRaw(`SELECT TOP 1 id FROM dbo.printed_items WHERE ean_code = ? AND (sap_code = N'' OR sap_code = ?)`, cleanEan, cleanSap).Scan(ctx, &existingID)
				} else {
					err = tx.NewRaw(`SELECT TOP 1 id FROM dbo.printed_items WHERE ean_code = ?`, cleanEan).Scan(ctx, &existingID)
				}
				if err == nil {
					found = true
				} else if !errors.Is(err, sql.ErrNoRows) {
					return err
				}
			}

			if found {
				_, err := tx.NewRaw(`
					UPDATE dbo.printed_items
					SET ean_code = CASE WHEN ? <> N'' THEN ? ELSE ean_code END,
						sap_code = CASE WHEN ? <> N'' THEN ? ELSE sap_code END,
						description = CASE WHEN ? <> N'' THEN ? ELSE description END,
						price_bs = ?,
						ref_price_usd = ?,
						printed_at = ?,
						updated_at = ?
					WHERE id = ?
				`, cleanEan, cleanEan, cleanSap, cleanSap, cleanDesc, cleanDesc, in.PriceBs, in.RefPriceUSD, printedAt, now, existingID).Exec(ctx)
				if err != nil {
					return err
				}
				if cleanSap != "" && cleanEan != "" {
					if _, err := tx.NewRaw(
						`DELETE FROM dbo.printed_items WHERE id <> ? AND (sap_code = ? OR (sap_code = N'' AND ean_code = ?))`,
						existingID, cleanSap, cleanEan,
					).Exec(ctx); err != nil {
						return err
					}
				}
			} else {
				rec := &domain.PrintedItem{
					ID:          domain.NewUUID(),
					EanCode:     cleanEan,
					SapCode:     cleanSap,
					Description: cleanDesc,
					PriceBs:     in.PriceBs,
					RefPriceUSD: in.RefPriceUSD,
					PrintedAt:   printedAt,
					UpdatedAt:   now,
				}
				if _, err := tx.NewInsert().Model(rec).Exec(ctx); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func deduplicateUpsertInputs(items []domain.PrintedItemUpsertInput) []domain.PrintedItemUpsertInput {
	out := make([]domain.PrintedItemUpsertInput, 0, len(items))
	idxByKey := make(map[string]int, len(items))
	for _, in := range items {
		sap := strings.TrimSpace(in.SapCode)
		ean := strings.TrimSpace(in.EanCode)
		if sap == "" && ean == "" {
			continue
		}
		key := "sap:" + sap
		if sap == "" {
			key = "ean:" + ean
		}
		if pos, exists := idxByKey[key]; exists {
			out[pos] = in
			continue
		}
		idxByKey[key] = len(out)
		out = append(out, in)
	}
	return out
}

func (r *printedItemRepository) GetPrintSettings(ctx context.Context) (*domain.PrintSettings, error) {
	settings := new(domain.PrintSettings)
	err := r.db.NewSelect().
		Model(settings).
		Where("id = ?", 1).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			now := time.Now().UTC()
			defaultSettings := &domain.PrintSettings{
				ID:             1,
				ToleranceMode:  domain.ToleranceModeAmountUSD,
				ToleranceValue: 0.05,
				CronTime:       "07:00",
				UpdatedAt:      now,
			}
			_, _ = r.db.NewInsert().Model(defaultSettings).Exec(ctx)
			return defaultSettings, nil
		}
		return nil, err
	}
	return settings, nil
}

func (r *printedItemRepository) UpdatePrintSettings(ctx context.Context, settings domain.PrintSettings) (*domain.PrintSettings, error) {
	now := time.Now().UTC()
	settings.ID = 1
	settings.UpdatedAt = now

	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var exists int
		if err := tx.NewRaw(`SELECT COUNT(1) FROM dbo.print_settings WHERE id = 1`).Scan(ctx, &exists); err != nil {
			return err
		}
		if exists == 0 {
			_, err := tx.NewInsert().Model(&settings).Exec(ctx)
			return err
		}
		_, err := tx.NewRaw(`
			UPDATE dbo.print_settings
			SET tolerance_mode = ?,
				tolerance_value = ?,
				cron_time = ?,
				updated_by = ?,
				updated_at = ?
			WHERE id = 1
		`, settings.ToleranceMode, settings.ToleranceValue, settings.CronTime, settings.UpdatedBy, settings.UpdatedAt).Exec(ctx)
		return err
	})
	if err != nil {
		return nil, err
	}
	return r.GetPrintSettings(ctx)
}

func (r *printedItemRepository) ReplaceOpenAlerts(ctx context.Context, runID domain.UUID, alerts []domain.PriceAlert) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewRaw(`DELETE FROM dbo.price_alerts WHERE status = ? OR (status = ? AND created_at < DATEADD(DAY, -7, SYSUTCDATETIME()))`, domain.AlertStatusOpen, domain.AlertStatusResolved).Exec(ctx); err != nil {
			return err
		}
		if len(alerts) == 0 {
			return nil
		}

		now := time.Now().UTC()
		for i := range alerts {
			if alerts[i].ID.IsZero() {
				alerts[i].ID = domain.NewUUID()
			}
			alerts[i].RunID = runID
			if alerts[i].Status == "" {
				alerts[i].Status = domain.AlertStatusOpen
			}
			if alerts[i].CreatedAt.IsZero() {
				alerts[i].CreatedAt = now
			}
			if _, err := tx.NewInsert().Model(&alerts[i]).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *printedItemRepository) ListAlerts(ctx context.Context, alertType string, status string) ([]domain.PriceAlert, error) {
	alerts := make([]domain.PriceAlert, 0)
	q := r.db.NewSelect().Model(&alerts)
	if cleanStatus := strings.TrimSpace(status); cleanStatus != "" && cleanStatus != "all" {
		q = q.Where("status = ?", cleanStatus)
	}
	if cleanType := strings.TrimSpace(alertType); cleanType != "" && cleanType != "all" {
		q = q.Where("alert_type = ?", cleanType)
	}
	err := q.OrderExpr("created_at DESC").Scan(ctx)
	return alerts, err
}

func (r *printedItemRepository) GetAlertSummary(ctx context.Context) (*domain.PriceAlertSummary, error) {
	type summaryRow struct {
		TotalOpen         int          `bun:"total_open"`
		PriceDriftCount   int          `bun:"price_drift_count"`
		PromoExpiredCount int          `bun:"promo_expired_count"`
		OutOfStockCount   int          `bun:"out_of_stock_count"`
		LastRunAt         sql.NullTime `bun:"last_run_at"`
	}

	var row summaryRow
	err := r.db.NewRaw(`
		SELECT
			ISNULL(SUM(CASE WHEN status = 'open' THEN 1 ELSE 0 END), 0) AS total_open,
			ISNULL(SUM(CASE WHEN status = 'open' AND alert_type = 'price_drift' THEN 1 ELSE 0 END), 0) AS price_drift_count,
			ISNULL(SUM(CASE WHEN status = 'open' AND alert_type = 'promo_expired' THEN 1 ELSE 0 END), 0) AS promo_expired_count,
			ISNULL(SUM(CASE WHEN status = 'open' AND alert_type = 'out_of_stock' THEN 1 ELSE 0 END), 0) AS out_of_stock_count,
			MAX(created_at) AS last_run_at
		FROM dbo.price_alerts
	`).Scan(ctx, &row)
	if err != nil {
		return nil, err
	}

	summary := &domain.PriceAlertSummary{
		TotalOpen:         row.TotalOpen,
		PriceDriftCount:   row.PriceDriftCount,
		PromoExpiredCount: row.PromoExpiredCount,
		OutOfStockCount:   row.OutOfStockCount,
	}
	if row.LastRunAt.Valid {
		t := row.LastRunAt.Time
		summary.LastRunAt = &t
	}
	return summary, nil
}

func (r *printedItemRepository) ResolveAlertsByCodes(ctx context.Context, sapCodes []string, eanCodes []string) error {
	cleanSaps := uniqueNonEmpty(sapCodes)
	cleanEans := uniqueNonEmpty(eanCodes)
	if len(cleanSaps) == 0 && len(cleanEans) == 0 {
		return nil
	}

	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		for _, sap := range cleanSaps {
			if _, err := tx.NewRaw(
				`DELETE FROM dbo.price_alerts WHERE status = ? AND sap_code = ?`,
				domain.AlertStatusOpen, sap,
			).Exec(ctx); err != nil {
				return err
			}
		}
		for _, ean := range cleanEans {
			if _, err := tx.NewRaw(
				`DELETE FROM dbo.price_alerts WHERE status = ? AND ean_code = ?`,
				domain.AlertStatusOpen, ean,
			).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

func uniqueNonEmpty(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		cleaned := strings.TrimSpace(v)
		if cleaned == "" {
			continue
		}
		if _, ok := seen[cleaned]; !ok {
			seen[cleaned] = struct{}{}
			out = append(out, cleaned)
		}
	}
	return out
}
