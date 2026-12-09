package domain

import "time"

type VTEXProduct struct {
	ProductID             string            `json:"productId"`
	ProductName           string            `json:"productName"`
	Brand                 string            `json:"brand"`
	BrandID               int64             `json:"brandId"`
	BrandImageURL         *string           `json:"brandImageUrl"`
	LinkText              string            `json:"linkText"`
	ProductReference      string            `json:"productReference"`
	ProductReferenceCode  string            `json:"productReferenceCode"`
	CategoryID            string            `json:"categoryId"`
	ProductTitle          string            `json:"productTitle"`
	MetaTagDescription    string            `json:"metaTagDescription"`
	ReleaseDate           time.Time         `json:"releaseDate"`
	ClusterHighlights     map[string]string `json:"clusterHighlights"`
	ProductClusters       map[string]string `json:"productClusters"`
	SearchableClusters    map[string]string `json:"searchableClusters"`
	Categories            []string          `json:"categories"`
	CategoriesIDs         []string          `json:"categoriesIds"`
	Link                  string            `json:"link"`
	PrincipioActivo       []string          `json:"Principio Activo"`
	Marca                 []string          `json:"Marca"`
	Recipe                []string          `json:"Recipe"`
	CaracteristicaFarma   []string          `json:"Caracteristica_Farma"`
	AllSpecifications     []string          `json:"allSpecifications"`
	AllSpecificationsGrps []string          `json:"allSpecificationsGroups"`
	Description           string            `json:"description"`
	Items                 []VTEXItem        `json:"items"`
	Videos                []any             `json:"Videos"`
	EstimatedDateArrival  *time.Time        `json:"estimatedDateArrival"`
}

type VTEXItem struct {
	ItemID          string        `json:"itemId"`
	Name            string        `json:"name"`
	NameComplete    string        `json:"nameComplete"`
	ComplementName  string        `json:"complementName"`
	EAN             string        `json:"ean"`
	ReferenceID     []ReferenceID `json:"referenceId"`
	MeasurementUnit string        `json:"measurementUnit"`
	UnitMultiplier  float64       `json:"unitMultiplier"`
	ModalType       *string       `json:"modalType"`
	IsKit           bool          `json:"isKit"`
	Images          []VTEXImage   `json:"images"`
	Sellers         []VTEXSeller  `json:"sellers"`
}

type ReferenceID struct {
	Key   string `json:"Key"`
	Value string `json:"Value"`
}

type VTEXImage struct {
	ImageID           string     `json:"imageId"`
	ImageLabel        string     `json:"imageLabel"`
	ImageTag          string     `json:"imageTag"`
	ImageURL          string     `json:"imageUrl"`
	ImageText         string     `json:"imageText"`
	ImageLastModified *time.Time `json:"imageLastModified"`
}

type VTEXSeller struct {
	SellerID        string          `json:"sellerId"`
	SellerName      string          `json:"sellerName"`
	AddToCartLink   string          `json:"addToCartLink"`
	SellerDefault   bool            `json:"sellerDefault"`
	CommertialOffer CommercialOffer `json:"commertialOffer"`
}

type CommercialOffer struct {
	DeliverySLASamplesPerRegion map[string]DeliverySLA `json:"DeliverySlaSamplesPerRegion"`
	Installments                []Installment          `json:"Installments"`
	DiscountHighLight           []any                  `json:"DiscountHighLight"`
	GiftSkuIDs                  []any                  `json:"GiftSkuIds"`
	Teasers                     []any                  `json:"Teasers"`
	PromotionTeasers            []any                  `json:"PromotionTeasers"`
	BuyTogether                 []any                  `json:"BuyTogether"`
	ItemMetadataAttachment      []any                  `json:"ItemMetadataAttachment"`
	Price                       float64                `json:"Price"`
	ListPrice                   float64                `json:"ListPrice"`
	PriceWithoutDiscount        float64                `json:"PriceWithoutDiscount"`
	FullSellingPrice            float64                `json:"FullSellingPrice"`
	PriceToken                  string                 `json:"PriceToken"`
	RewardValue                 float64                `json:"RewardValue"`
	PriceValidUntil             *time.Time             `json:"PriceValidUntil"`
	AvailableQuantity           int                    `json:"AvailableQuantity"`
	IsAvailable                 bool                   `json:"IsAvailable"`
	Tax                         float64                `json:"Tax"`
	DeliverySLASamples          []any                  `json:"DeliverySlaSamples"`
	GetInfoErrorMessage         *string                `json:"GetInfoErrorMessage"`
	CacheVersionUsedToCallChk   string                 `json:"CacheVersionUsedToCallCheckout"`
	PaymentOptions              PaymentOptions         `json:"PaymentOptions"`
	Payments                    []any                  `json:"Payments"`
	GiftCards                   []any                  `json:"GiftCards"`
	GiftCardMessages            []any                  `json:"GiftCardMessages"`
	AvailableAccounts           []any                  `json:"AvailableAccounts"`
	AvailableTokens             []any                  `json:"AvailableTokens"`
}

type DeliverySLA struct {
	DeliverySLAPerTypes []any   `json:"DeliverySlaPerTypes"`
	Region              *string `json:"Region"`
}

type Installment struct {
	Value                      float64 `json:"Value"`
	InterestRate               float64 `json:"InterestRate"`
	TotalValuePlusInterestRate float64 `json:"TotalValuePlusInterestRate"`
	NumberOfInstallments       int     `json:"NumberOfInstallments"`
	PaymentSystemName          string  `json:"PaymentSystemName"`
	PaymentSystemGroupName     string  `json:"PaymentSystemGroupName"`
	Name                       string  `json:"Name"`
}

type PaymentOptions struct {
	InstallmentOptions []InstallmentOption `json:"installmentOptions"`
	PaymentSystems     []PaymentSystem     `json:"paymentSystems"`
}

type InstallmentOption struct {
	PaymentSystem    string              `json:"paymentSystem"`
	BIN              *string             `json:"bin"`
	PaymentName      string              `json:"paymentName"`
	PaymentGroupName string              `json:"paymentGroupName"`
	Value            float64             `json:"value"`
	Installments     []InstallmentDetail `json:"installments"`
}

type InstallmentDetail struct {
	Count                   int                     `json:"count"`
	HasInterestRate         bool                    `json:"hasInterestRate"`
	InterestRate            float64                 `json:"interestRate"`
	Value                   float64                 `json:"value"`
	Total                   float64                 `json:"total"`
	SellerMerchantInstallms []SellerMerchantInstall `json:"sellerMerchantInstallments"`
}

type SellerMerchantInstall struct {
	ID    string  `json:"id"`
	Count int     `json:"count"`
	Value float64 `json:"value"`
	Total float64 `json:"total"`
}

type PaymentSystem struct {
	ID                     int        `json:"id"`
	Name                   string     `json:"name"`
	GroupName              string     `json:"groupName"`
	Validator              *string    `json:"validator"`
	StringID               string     `json:"stringId"`
	Template               string     `json:"template"`
	RequiresDocument       bool       `json:"requiresDocument"`
	IsCustom               bool       `json:"isCustom"`
	Description            *string    `json:"description"`
	RequiresAuthentication bool       `json:"requiresAuthentication"`
	DueDate                *time.Time `json:"dueDate"`
	AvailablePayments      *string    `json:"availablePayments"`
}
