package domain

import "time"

type ProductConsultant struct {
	IsBlocked   bool       `json:"isBlocked"`
	BarCode     int64      `json:"barCode"`
	ArticleCode int64      `json:"articleCode"`
	Description string     `json:"description"`
	Prices      Prices     `json:"prices"`
	Promotion   *Promotion `json:"promotion"`
	Rate        Rate       `json:"rate"`
}

type Prices struct {
	Base           float64  `json:"base"`
	Tax            float64  `json:"tax"`
	TaxAmount      *float64 `json:"taxAmount,omitempty"`
	PriceWithTax   float64  `json:"priceWithTax"`
	ReferencePrice float64  `json:"referencePrice"`
}

type Promotion struct {
	Name               *string  `json:"name"`
	BasePrice          *float64 `json:"basePrice"`
	TaxAmount          *float64 `json:"taxAmount,omitempty"`
	PriceWithTax       *float64 `json:"priceWithTax"`
	ReferencePrice     *float64 `json:"referencePrice"`
	DolarSavings       *float64 `json:"dolarSavings"`
	DiscountPercentage *float64 `json:"discountPercentage"`
	Savings            *float64 `json:"savings"`
}

type Rate struct {
	ValidDate *time.Time `json:"validDate,omitempty"`
	Dollar    *float64   `json:"dollar,omitempty"`
	Euro      *float64   `json:"euro,omitempty"`
}
