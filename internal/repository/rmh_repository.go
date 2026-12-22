package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"github.com/uptrace/bun"
)

type RMHRepository interface {
	GetUSDRate(ctx context.Context) (float64, error)
	GetItemByCode(ctx context.Context, code string) (*domain.RMHItemSnapshot, error)
	GetItemBySapOrEan(ctx context.Context, sapCode, eanCode string) (*domain.RMHItemSnapshot, error)
	StreamFloorItems(ctx context.Context, includeAlias bool, fn func(domain.RMHItemSnapshot) error) error
	StreamExpiredPromotions(ctx context.Context, fn func(domain.RMHItemSnapshot) error) error
}

type rmhRepository struct {
	db *bun.DB
}

func NewRMHRepository(rmhDB *bun.DB) RMHRepository {
	return &rmhRepository{db: rmhDB}
}

func (r *rmhRepository) GetUSDRate(ctx context.Context) (float64, error) {
	var rate float64
	err := r.db.NewRaw(`
		SELECT TOP 1
			CAST(ROUND(1.0 / CAST(ExchangeRate AS DECIMAL(18, 8)), 2) AS FLOAT) AS usd_rate
		FROM [dbo].[Currency] WITH (NOLOCK)
		WHERE Code = 'USD'
		  AND ExchangeRate > 0
	`).Scan(ctx, &rate)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, domain.ErrNotFound
		}
		return 0, err
	}
	return rate, nil
}

func (r *rmhRepository) GetItemByCode(ctx context.Context, code string) (*domain.RMHItemSnapshot, error) {
	cleaned := strings.TrimSpace(code)
	if cleaned == "" {
		return nil, domain.ErrNotFound
	}

	item, err := r.findByAlias(ctx, cleaned)
	if err == nil {
		return item, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	return r.findByLookupCode(ctx, cleaned)
}

func (r *rmhRepository) GetItemBySapOrEan(ctx context.Context, sapCode, eanCode string) (*domain.RMHItemSnapshot, error) {
	cleanSap := strings.TrimSpace(sapCode)
	cleanEan := strings.TrimSpace(eanCode)

	if cleanSap != "" {
		item, err := r.findByLookupCode(ctx, cleanSap)
		if err == nil {
			if item.AliasCode == "" && cleanEan != "" {
				item.AliasCode = cleanEan
			}
			return item, nil
		}
		if !errors.Is(err, domain.ErrNotFound) {
			return nil, err
		}
	}

	if cleanEan != "" {
		return r.findByAlias(ctx, cleanEan)
	}

	return nil, domain.ErrNotFound
}

func (r *rmhRepository) findByAlias(ctx context.Context, alias string) (*domain.RMHItemSnapshot, error) {
	var row domain.RMHItemSnapshot
	err := r.db.NewRaw(`
		SELECT TOP 1
			I.ID AS item_id,
			ISNULL(I.ItemLookupCode, '') AS item_lookup_code,
			ISNULL(A.Alias, '') AS alias_code,
			ISNULL(I.Description, '') AS description,
			CAST(ISNULL(I.Inactive, 0) AS BIT) AS inactive,
			CAST(ISNULL(I.Quantity, 0) AS FLOAT) AS quantity,
			CAST(ISNULL(I.QuantityCommitted, 0) AS FLOAT) AS quantity_committed,
			CAST(ISNULL(I.Price, 0) AS FLOAT) AS price,
			CAST(ISNULL(I.SalePrice, 0) AS FLOAT) AS sale_price,
			I.SaleStartDate AS sale_start_date,
			I.SaleEndDate AS sale_end_date,
			CAST(ISNULL(T.Percentage, 0) AS FLOAT) AS tax_percentage,
			ISNULL(I.QuantityDiscountID, 0) AS quantity_discount_id,
			ISNULL(QD.Description, '') AS qd_description,
			CAST(ISNULL(QD.Quantity1, 0) AS FLOAT) AS qd_quantity1,
			CAST(ISNULL(QD.PercentOffPrice1, 0) AS FLOAT) AS qd_percent_off_price1
		FROM [dbo].[Alias] AS A WITH (NOLOCK)
		INNER JOIN [dbo].[Item] AS I WITH (NOLOCK)
			ON I.ID = A.ItemID
		LEFT JOIN [dbo].[Tax] AS T WITH (NOLOCK)
			ON T.ID = I.TaxID
		LEFT JOIN [dbo].[QuantityDiscount] AS QD WITH (NOLOCK)
			ON QD.ID = I.QuantityDiscountID
		WHERE A.Alias = ?
		ORDER BY I.Inactive ASC, I.ID ASC
	`, alias).Scan(ctx, &row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *rmhRepository) findByLookupCode(ctx context.Context, lookupCode string) (*domain.RMHItemSnapshot, error) {
	var row domain.RMHItemSnapshot
	err := r.db.NewRaw(`
		SELECT TOP 1
			I.ID AS item_id,
			ISNULL(I.ItemLookupCode, '') AS item_lookup_code,
			ISNULL((
				SELECT TOP 1 A.Alias
				FROM [dbo].[Alias] AS A WITH (NOLOCK)
				WHERE A.ItemID = I.ID
				ORDER BY A.Alias ASC
			), '') AS alias_code,
			ISNULL(I.Description, '') AS description,
			CAST(ISNULL(I.Inactive, 0) AS BIT) AS inactive,
			CAST(ISNULL(I.Quantity, 0) AS FLOAT) AS quantity,
			CAST(ISNULL(I.QuantityCommitted, 0) AS FLOAT) AS quantity_committed,
			CAST(ISNULL(I.Price, 0) AS FLOAT) AS price,
			CAST(ISNULL(I.SalePrice, 0) AS FLOAT) AS sale_price,
			I.SaleStartDate AS sale_start_date,
			I.SaleEndDate AS sale_end_date,
			CAST(ISNULL(T.Percentage, 0) AS FLOAT) AS tax_percentage,
			ISNULL(I.QuantityDiscountID, 0) AS quantity_discount_id,
			ISNULL(QD.Description, '') AS qd_description,
			CAST(ISNULL(QD.Quantity1, 0) AS FLOAT) AS qd_quantity1,
			CAST(ISNULL(QD.PercentOffPrice1, 0) AS FLOAT) AS qd_percent_off_price1
		FROM [dbo].[Item] AS I WITH (NOLOCK)
		LEFT JOIN [dbo].[Tax] AS T WITH (NOLOCK)
			ON T.ID = I.TaxID
		LEFT JOIN [dbo].[QuantityDiscount] AS QD WITH (NOLOCK)
			ON QD.ID = I.QuantityDiscountID
		WHERE I.ItemLookupCode = ?
		ORDER BY I.Inactive ASC, I.ID ASC
	`, lookupCode).Scan(ctx, &row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *rmhRepository) StreamFloorItems(ctx context.Context, includeAlias bool, fn func(domain.RMHItemSnapshot) error) error {
	query := `
		SELECT
			I.ID,
			ISNULL(I.ItemLookupCode, ''),
			'',
			ISNULL(I.Description, ''),
			CAST(ISNULL(I.Inactive, 0) AS BIT),
			CAST(ISNULL(I.Quantity, 0) AS FLOAT),
			CAST(ISNULL(I.QuantityCommitted, 0) AS FLOAT),
			CAST(ISNULL(I.Price, 0) AS FLOAT),
			CAST(ISNULL(I.SalePrice, 0) AS FLOAT),
			I.SaleStartDate,
			I.SaleEndDate,
			CAST(ISNULL(T.Percentage, 0) AS FLOAT),
			ISNULL(I.QuantityDiscountID, 0),
			ISNULL(QD.Description, ''),
			CAST(ISNULL(QD.Quantity1, 0) AS FLOAT),
			CAST(ISNULL(QD.PercentOffPrice1, 0) AS FLOAT)
		FROM [dbo].[Item] AS I WITH (NOLOCK)
		LEFT JOIN [dbo].[Tax] AS T WITH (NOLOCK)
			ON T.ID = I.TaxID
		LEFT JOIN [dbo].[QuantityDiscount] AS QD WITH (NOLOCK)
			ON QD.ID = I.QuantityDiscountID
	`
	if includeAlias {
		query = `
			SELECT
				I.ID,
				ISNULL(I.ItemLookupCode, ''),
				ISNULL(A.Alias, ''),
				ISNULL(I.Description, ''),
				CAST(ISNULL(I.Inactive, 0) AS BIT),
				CAST(ISNULL(I.Quantity, 0) AS FLOAT),
				CAST(ISNULL(I.QuantityCommitted, 0) AS FLOAT),
				CAST(ISNULL(I.Price, 0) AS FLOAT),
				CAST(ISNULL(I.SalePrice, 0) AS FLOAT),
				I.SaleStartDate,
				I.SaleEndDate,
				CAST(ISNULL(T.Percentage, 0) AS FLOAT),
				ISNULL(I.QuantityDiscountID, 0),
				ISNULL(QD.Description, ''),
				CAST(ISNULL(QD.Quantity1, 0) AS FLOAT),
				CAST(ISNULL(QD.PercentOffPrice1, 0) AS FLOAT)
			FROM [dbo].[Item] AS I WITH (NOLOCK)
			LEFT JOIN [dbo].[Tax] AS T WITH (NOLOCK)
				ON T.ID = I.TaxID
			LEFT JOIN [dbo].[QuantityDiscount] AS QD WITH (NOLOCK)
				ON QD.ID = I.QuantityDiscountID
			LEFT JOIN [dbo].[Alias] AS A WITH (NOLOCK)
				ON A.ItemID = I.ID
		`
	}

	return r.streamQuery(ctx, query, fn)
}

func (r *rmhRepository) StreamExpiredPromotions(ctx context.Context, fn func(domain.RMHItemSnapshot) error) error {
	query := `
		SELECT
			I.ID,
			ISNULL(I.ItemLookupCode, ''),
			ISNULL((
				SELECT TOP 1 A.Alias
				FROM [dbo].[Alias] AS A WITH (NOLOCK)
				WHERE A.ItemID = I.ID
				ORDER BY A.Alias ASC
			), ''),
			ISNULL(I.Description, ''),
			CAST(ISNULL(I.Inactive, 0) AS BIT),
			CAST(ISNULL(I.Quantity, 0) AS FLOAT),
			CAST(ISNULL(I.QuantityCommitted, 0) AS FLOAT),
			CAST(ISNULL(I.Price, 0) AS FLOAT),
			CAST(ISNULL(I.SalePrice, 0) AS FLOAT),
			I.SaleStartDate,
			I.SaleEndDate,
			CAST(ISNULL(T.Percentage, 0) AS FLOAT),
			ISNULL(I.QuantityDiscountID, 0),
			ISNULL(QD.Description, ''),
			CAST(ISNULL(QD.Quantity1, 0) AS FLOAT),
			CAST(ISNULL(QD.PercentOffPrice1, 0) AS FLOAT)
		FROM [dbo].[Item] AS I WITH (NOLOCK)
		LEFT JOIN [dbo].[Tax] AS T WITH (NOLOCK)
			ON T.ID = I.TaxID
		LEFT JOIN [dbo].[QuantityDiscount] AS QD WITH (NOLOCK)
			ON QD.ID = I.QuantityDiscountID
		WHERE I.Inactive = 0
		  AND I.Quantity > 0
		  AND I.SaleEndDate IS NOT NULL
		  AND I.SaleEndDate <= CAST(GETDATE() AS DATE)
		  AND I.SaleEndDate >= DATEADD(DAY, -7, CAST(GETDATE() AS DATE))
	`
	return r.streamQuery(ctx, query, fn)
}

func (r *rmhRepository) streamQuery(ctx context.Context, query string, fn func(domain.RMHItemSnapshot) error) error {
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var row domain.RMHItemSnapshot
		var saleStart sql.NullTime
		var saleEnd sql.NullTime
		if err := rows.Scan(
			&row.ItemID,
			&row.ItemLookupCode,
			&row.AliasCode,
			&row.Description,
			&row.Inactive,
			&row.Quantity,
			&row.QuantityCommitted,
			&row.Price,
			&row.SalePrice,
			&saleStart,
			&saleEnd,
			&row.TaxPercentage,
			&row.QuantityDiscountID,
			&row.QDDescription,
			&row.QDQuantity1,
			&row.QDPercentOffPrice1,
		); err != nil {
			return err
		}
		if saleStart.Valid {
			t := saleStart.Time
			row.SaleStartDate = &t
		}
		if saleEnd.Valid {
			t := saleEnd.Time
			row.SaleEndDate = &t
		}
		row.ItemLookupCode = strings.TrimSpace(row.ItemLookupCode)
		row.AliasCode = strings.TrimSpace(row.AliasCode)
		row.Description = strings.TrimSpace(row.Description)
		row.QDDescription = strings.TrimSpace(row.QDDescription)

		if err := fn(row); err != nil {
			return err
		}
	}

	if err := rows.Err(); err != nil {
		return err
	}

	return nil
}
