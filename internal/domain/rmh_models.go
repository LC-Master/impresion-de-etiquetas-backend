package domain

import (
	"time"

	"github.com/uptrace/bun"
)

const (
	ToleranceModeAmountUSD = "amount_usd"
	ToleranceModeAmountBS  = "amount_bs"
	ToleranceModePercent   = "percent"
)

const (
	AlertTypePriceDrift   = "price_drift"
	AlertTypePromoExpired = "promo_expired"
	AlertTypeOutOfStock   = "out_of_stock"
)

const (
	AlertStatusOpen     = "open"
	AlertStatusResolved = "resolved"
)

const (
	ItemStatusOK            = "ok"
	ItemStatusOutOfStock    = "out_of_stock"
	ItemStatusInactive      = "inactive"
	ItemStatusPriceOutdated = "price_outdated"
	ItemStatusPromoExpired  = "promo_expired"
	ItemStatusNeverPrinted  = "never_printed"
)

type PrintedItem struct {
	bun.BaseModel `bun:"table:printed_items,alias:pi"`

	ID          UUID      `bun:"id,pk,type:uniqueidentifier" json:"id"`
	EanCode     string    `bun:"ean_code,notnull" json:"ean_code"`
	SapCode     string    `bun:"sap_code,notnull" json:"sap_code"`
	Description string    `bun:"description,notnull" json:"description"`
	PriceBs     float64   `bun:"price_bs,notnull" json:"price_bs"`
	RefPriceUSD float64   `bun:"ref_price_usd,notnull" json:"ref_price_usd"`
	PrintedAt   time.Time `bun:"printed_at,notnull" json:"printed_at"`
	UpdatedAt   time.Time `bun:"updated_at,notnull" json:"updated_at"`
}

type PrintSettings struct {
	bun.BaseModel `bun:"table:print_settings,alias:ps"`

	ID             int       `bun:"id,pk" json:"id"`
	ToleranceMode  string    `bun:"tolerance_mode,notnull" json:"tolerance_mode"`
	ToleranceValue float64   `bun:"tolerance_value,notnull" json:"tolerance_value"`
	CronTime       string    `bun:"cron_time,notnull" json:"cron_time"`
	UpdatedBy      *UUID     `bun:"updated_by,type:uniqueidentifier" json:"updated_by,omitempty"`
	UpdatedAt      time.Time `bun:"updated_at,notnull" json:"updated_at"`
}

type PriceAlert struct {
	bun.BaseModel `bun:"table:price_alerts,alias:pa"`

	ID             UUID       `bun:"id,pk,type:uniqueidentifier" json:"id"`
	RunID          UUID       `bun:"run_id,notnull,type:uniqueidentifier" json:"run_id"`
	EanCode        string     `bun:"ean_code,notnull" json:"ean_code"`
	SapCode        string     `bun:"sap_code,notnull" json:"sap_code"`
	Description    string     `bun:"description,notnull" json:"description"`
	AlertType      string     `bun:"alert_type,notnull" json:"alert_type"`
	PrintedPriceBs *float64   `bun:"printed_price_bs" json:"printed_price_bs,omitempty"`
	CurrentPriceBs float64    `bun:"current_price_bs,notnull" json:"current_price_bs"`
	PrintedRefUSD  *float64   `bun:"printed_ref_usd" json:"printed_ref_usd,omitempty"`
	CurrentRefUSD  float64    `bun:"current_ref_usd,notnull" json:"current_ref_usd"`
	CurrentStock   float64    `bun:"current_stock,notnull" json:"current_stock"`
	SaleEndDate    *time.Time `bun:"sale_end_date" json:"sale_end_date,omitempty"`
	Status         string     `bun:"status,notnull" json:"status"`
	CreatedAt      time.Time  `bun:"created_at,notnull" json:"created_at"`
}

type RMHItemSnapshot struct {
	ItemID             int64      `bun:"item_id"`
	ItemLookupCode     string     `bun:"item_lookup_code"`
	AliasCode          string     `bun:"alias_code"`
	Description        string     `bun:"description"`
	Inactive           bool       `bun:"inactive"`
	Quantity           float64    `bun:"quantity"`
	QuantityCommitted  float64    `bun:"quantity_committed"`
	Price              float64    `bun:"price"`
	SalePrice          float64    `bun:"sale_price"`
	SaleStartDate      *time.Time `bun:"sale_start_date"`
	SaleEndDate        *time.Time `bun:"sale_end_date"`
	TaxPercentage      float64    `bun:"tax_percentage"`
	QuantityDiscountID int64      `bun:"quantity_discount_id"`
	QDDescription      string     `bun:"qd_description"`
	QDQuantity1        float64    `bun:"qd_quantity1"`
	QDPercentOffPrice1 float64    `bun:"qd_percent_off_price1"`
}

type RMHPriceEvaluation struct {
	RMHFound        bool       `json:"rmh_found"`
	HasInventory    bool       `json:"has_inventory"`
	Inactive        bool       `json:"inactive"`
	CurrentStock    float64    `json:"current_stock"`
	CurrentPriceBs  float64    `json:"current_price_bs"`
	CurrentRefUSD   float64    `json:"current_ref_usd"`
	USDRate         float64    `json:"usd_rate"`
	HasLastPrinted  bool       `json:"has_last_printed"`
	PrintedPriceBs  *float64   `json:"printed_price_bs,omitempty"`
	PrintedRefUSD   *float64   `json:"printed_ref_usd,omitempty"`
	LastPrintedAt   *time.Time `json:"last_printed_at,omitempty"`
	DiffBs          float64    `json:"diff_bs"`
	DiffUSD         float64    `json:"diff_usd"`
	DiffPercent     float64    `json:"diff_percent"`
	IsPriceOutdated bool       `json:"is_price_outdated"`
	IsPromoExpired  bool       `json:"is_promo_expired"`
	SaleEndDate     *time.Time `json:"sale_end_date,omitempty"`
	NeedsReprint    bool       `json:"needs_reprint"`
	Status          string     `json:"status"`
	ToleranceMode   string     `json:"tolerance_mode"`
	ToleranceValue  float64    `json:"tolerance_value"`
}

type OnDemandValidationResponse struct {
	Code        string             `json:"code"`
	EanCode     string             `json:"ean_code"`
	SapCode     string             `json:"sap_code"`
	Description string             `json:"description"`
	Validation  RMHPriceEvaluation `json:"validation"`
	Product     *ProductConsultant `json:"product,omitempty"`
}

type PrintedItemWithStatus struct {
	ID              UUID       `json:"id"`
	EanCode         string     `json:"ean_code"`
	SapCode         string     `json:"sap_code"`
	Description     string     `json:"description"`
	PriceBs         float64    `json:"price_bs"`
	RefPriceUSD     float64    `json:"ref_price_usd"`
	PrintedAt       time.Time  `json:"printed_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	RMHFound        bool       `json:"rmh_found"`
	HasInventory    bool       `json:"has_inventory"`
	Inactive        bool       `json:"inactive"`
	CurrentStock    float64    `json:"current_stock"`
	CurrentPriceBs  float64    `json:"current_price_bs"`
	CurrentRefUSD   float64    `json:"current_ref_usd"`
	DiffBs          float64    `json:"diff_bs"`
	DiffUSD         float64    `json:"diff_usd"`
	DiffPercent     float64    `json:"diff_percent"`
	IsPriceOutdated bool       `json:"is_price_outdated"`
	IsPromoExpired  bool       `json:"is_promo_expired"`
	SaleEndDate     *time.Time `json:"sale_end_date,omitempty"`
	Status          string     `json:"status"`
}

type PrintedItemsListResponse struct {
	Items          []PrintedItemWithStatus `json:"items"`
	Total          int                     `json:"total"`
	OutdatedCount  int                     `json:"outdated_count"`
	OutOfStockCnt  int                     `json:"out_of_stock_count"`
	USDRate        float64                 `json:"usd_rate"`
	ToleranceMode  string                  `json:"tolerance_mode"`
	ToleranceValue float64                 `json:"tolerance_value"`
}

type PriceAlertSummary struct {
	TotalOpen         int        `json:"total_open"`
	PriceDriftCount   int        `json:"price_drift_count"`
	PromoExpiredCount int        `json:"promo_expired_count"`
	OutOfStockCount   int        `json:"out_of_stock_count"`
	LastRunAt         *time.Time `json:"last_run_at,omitempty"`
}

type PriceAlertsResponse struct {
	Summary PriceAlertSummary `json:"summary"`
	Alerts  []PriceAlert      `json:"alerts"`
}

type AuditRunSummary struct {
	RunID             UUID      `json:"run_id"`
	ScannedItems      int       `json:"scanned_items"`
	MatchedPrinted    int       `json:"matched_printed"`
	PriceDriftCount   int       `json:"price_drift_count"`
	PromoExpiredCount int       `json:"promo_expired_count"`
	OutOfStockCount   int       `json:"out_of_stock_count"`
	TotalAlerts       int       `json:"total_alerts"`
	USDRate           float64   `json:"usd_rate"`
	ExecutedAt        time.Time `json:"executed_at"`
}

type PrintedItemUpsertInput struct {
	EanCode     string
	SapCode     string
	Description string
	PriceBs     float64
	RefPriceUSD float64
	PrintedAt   time.Time
}
