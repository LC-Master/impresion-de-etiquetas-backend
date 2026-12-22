package domain

import (
	"errors"
	"time"

	"github.com/uptrace/bun"
)

const (
	RoleAdmin    = "admin"
	RoleOperator = "operator"
)

var (
	ErrNotFound                = errors.New("recurso no encontrado")
	ErrConflict                = errors.New("conflicto de recurso")
	ErrForbidden               = errors.New("no tienes permisos para realizar esta acción")
	ErrInvalidCredentials      = errors.New("usuario o contraseña incorrectos")
	ErrHierarchyMismatch       = errors.New("la ubicación no corresponde a una jerarquía válida")
	ErrInvalidInput            = errors.New("datos de entrada inválidos")
	ErrSecurityQuestionsNotSet = errors.New("no se encontraron preguntas de seguridad configuradas para este usuario")
	ErrSecurityAnswersInvalid  = errors.New("una o más respuestas de seguridad son incorrectas")
)

type CreateUserInput struct {
	Username string
	FullName string
	Password string
	Role     string
}

type UpdateUserInput struct {
	Username string
	FullName string
	Role     string
	Password string
}

type User struct {
	bun.BaseModel `bun:"table:users,alias:u"`

	ID           UUID      `bun:"id,pk,type:uniqueidentifier" json:"id"`
	Username     string    `bun:"username,notnull" json:"username"`
	FullName     string    `bun:"full_name,notnull" json:"full_name"`
	PasswordHash string    `bun:"password_hash,notnull" json:"-"`
	Role         string    `bun:"role,notnull" json:"role"`
	IsActive     bool      `bun:"is_active,notnull" json:"is_active"`
	CreatedAt    time.Time `bun:"created_at,notnull" json:"created_at"`
	UpdatedAt    time.Time `bun:"updated_at,notnull" json:"updated_at"`
}

type UserSecurityQuestion struct {
	bun.BaseModel `bun:"table:user_security_questions,alias:usq"`

	ID            UUID      `bun:"id,pk,type:uniqueidentifier" json:"id"`
	UserID        UUID      `bun:"user_id,notnull,type:uniqueidentifier" json:"user_id"`
	QuestionOrder int       `bun:"question_order,notnull" json:"question_order"`
	Question      string    `bun:"question,notnull" json:"question"`
	AnswerHash    string    `bun:"answer_hash,notnull" json:"-"`
	CreatedAt     time.Time `bun:"created_at,notnull" json:"created_at"`
	UpdatedAt     time.Time `bun:"updated_at,notnull" json:"updated_at"`
}

type SecurityQuestionInput struct {
	Question string `json:"question" zog:"question"`
	Answer   string `json:"answer" zog:"answer"`
}

type PublicSecurityQuestion struct {
	QuestionOrder int    `json:"question_order"`
	Question      string `json:"question"`
}

type AuthLoginResult struct {
	Token                  string `json:"token"`
	User                   *User  `json:"user"`
	IsFirstUser            bool   `json:"is_first_user"`
	NeedsSecurityQuestions bool   `json:"needs_security_questions"`
}

type UserProfileResponse struct {
	*User
	NeedsSecurityQuestions bool `json:"needs_security_questions"`
}

type Aisle struct {
	bun.BaseModel `bun:"table:aisles,alias:a"`

	ID        UUID      `bun:"id,pk,type:uniqueidentifier" json:"id"`
	Name      string    `bun:"name,notnull" json:"name"`
	SortOrder int       `bun:"sort_order,notnull" json:"sort_order"`
	IsActive  bool      `bun:"is_active,notnull" json:"is_active"`
	CreatedAt time.Time `bun:"created_at,notnull" json:"created_at"`
}

type Gondola struct {
	bun.BaseModel `bun:"table:gondolas,alias:g"`

	ID        UUID      `bun:"id,pk,type:uniqueidentifier" json:"id"`
	AisleID   UUID      `bun:"aisle_id,notnull,type:uniqueidentifier" json:"aisle_id"`
	Name      string    `bun:"name,notnull" json:"name"`
	SortOrder int       `bun:"sort_order,notnull" json:"sort_order"`
	IsActive  bool      `bun:"is_active,notnull" json:"is_active"`
	CreatedAt time.Time `bun:"created_at,notnull" json:"created_at"`
}

type Level struct {
	bun.BaseModel `bun:"table:levels,alias:l"`

	ID        UUID      `bun:"id,pk,type:uniqueidentifier" json:"id"`
	GondolaID UUID      `bun:"gondola_id,notnull,type:uniqueidentifier" json:"gondola_id"`
	Name      string    `bun:"name,notnull" json:"name"`
	SortOrder int       `bun:"sort_order,notnull" json:"sort_order"`
	IsActive  bool      `bun:"is_active,notnull" json:"is_active"`
	CreatedAt time.Time `bun:"created_at,notnull" json:"created_at"`
}

type LabelList struct {
	bun.BaseModel `bun:"table:label_lists,alias:ll"`

	ID        UUID            `bun:"id,pk,type:uniqueidentifier" json:"id"`
	AisleID   UUID            `bun:"aisle_id,notnull,type:uniqueidentifier" json:"aisle_id"`
	GondolaID UUID            `bun:"gondola_id,notnull,type:uniqueidentifier" json:"gondola_id"`
	LevelID   UUID            `bun:"level_id,notnull,type:uniqueidentifier" json:"level_id"`
	UserID    *UUID           `bun:"user_id,type:uniqueidentifier" json:"user_id,omitempty"`
	Status    string          `bun:"status,notnull" json:"status"`
	CreatedAt time.Time       `bun:"created_at,notnull" json:"created_at"`
	UpdatedAt time.Time       `bun:"updated_at,notnull" json:"updated_at"`
	Items     []LabelListItem `bun:"rel:has-many,join:id=list_id" json:"items"`
}

type LabelListItem struct {
	bun.BaseModel `bun:"table:label_list_items,alias:lli"`

	ID          UUID      `bun:"id,pk,type:uniqueidentifier" json:"id"`
	ListID      UUID      `bun:"list_id,notnull,type:uniqueidentifier" json:"list_id"`
	Barcode     *string   `bun:"barcode" json:"barcode"`
	SapCode     *string   `bun:"sap_code" json:"sap_code"`
	Description string    `bun:"description,notnull" json:"description"`
	Quantity    int       `bun:"quantity,notnull" json:"quantity"`
	SortOrder   int       `bun:"sort_order,notnull" json:"sort_order"`
	CreatedAt   time.Time `bun:"created_at,notnull" json:"created_at"`
}

type PrintCertification struct {
	bun.BaseModel `bun:"table:print_certifications,alias:pc"`

	ID            UUID      `bun:"id,pk,type:uniqueidentifier" json:"id"`
	UserID        *UUID     `bun:"user_id,type:uniqueidentifier" json:"user_id,omitempty"`
	ListID        *UUID     `bun:"list_id,type:uniqueidentifier" json:"list_id,omitempty"`
	Barcode       *string   `bun:"barcode" json:"barcode"`
	SapCode       *string   `bun:"sap_code" json:"sap_code"`
	Description   string    `bun:"description,notnull" json:"description"`
	RecordedStock float64   `bun:"recorded_stock,notnull" json:"recorded_stock"`
	Quantity      int       `bun:"quantity,notnull" json:"quantity"`
	PrinterModel  string    `bun:"printer_model,notnull" json:"printer_model"`
	CreatedAt     time.Time `bun:"created_at,notnull" json:"created_at"`
}

type AuthClaims struct {
	UserID   UUID   `json:"user_id"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
	Iat      int64  `json:"iat"`
	Exp      int64  `json:"exp"`
}

type LevelHierarchy struct {
	LevelID        UUID   `bun:"level_id"`
	LevelName      string `bun:"level_name"`
	LevelSortOrder int    `bun:"level_sort_order"`
	GondolaID      UUID   `bun:"gondola_id"`
	GondolaName    string `bun:"gondola_name"`
	AisleID        UUID   `bun:"aisle_id"`
	AisleName      string `bun:"aisle_name"`
}

type ReorderEntry struct {
	ID        UUID `json:"id"`
	SortOrder int  `json:"sort_order"`
}

type BatchPrintItemRow struct {
	ItemID         UUID      `bun:"item_id"`
	ListID         UUID      `bun:"list_id"`
	LevelID        UUID      `bun:"level_id"`
	LevelName      string    `bun:"level_name"`
	LevelSortOrder int       `bun:"level_sort_order"`
	GondolaID      UUID      `bun:"gondola_id"`
	GondolaName    string    `bun:"gondola_name"`
	AisleID        UUID      `bun:"aisle_id"`
	AisleName      string    `bun:"aisle_name"`
	Barcode        *string   `bun:"barcode"`
	SapCode        *string   `bun:"sap_code"`
	Description    string    `bun:"description"`
	Quantity       int       `bun:"quantity"`
	ItemSortOrder  int       `bun:"item_sort_order"`
	CreatedAt      time.Time `bun:"created_at"`
}

type ERPProductLive struct {
	ProductConsultant
	Stock      float64 `json:"stock"`
	StockKnown bool    `json:"stockKnown"`
}

type PrintPreviewItem struct {
	ItemID                UUID                `json:"item_id"`
	ListID                UUID                `json:"list_id"`
	LevelID               UUID                `json:"level_id"`
	LevelName             string              `json:"level_name"`
	LevelSortOrder        int                 `json:"level_sort_order"`
	ItemSortOrder         int                 `json:"sort_order"`
	Barcode               *string             `json:"barcode"`
	SapCode               *string             `json:"sap_code"`
	Description           string              `json:"description"`
	Quantity              int                 `json:"quantity"`
	CurrentStock          float64             `json:"current_stock"`
	HasInventory          bool                `json:"has_inventory"`
	Inactive              bool                `json:"inactive"`
	IsPriceOutdated       bool                `json:"is_price_outdated"`
	PrintedPriceBs        *float64            `json:"printed_price_bs,omitempty"`
	PrintedRefUSD         *float64            `json:"printed_ref_usd,omitempty"`
	LastPrintedAt         *time.Time          `json:"last_printed_at,omitempty"`
	CurrentPrice          float64             `json:"current_price"`
	CurrentReferencePrice float64             `json:"current_reference_price"`
	RequiresCertification bool                `json:"requires_certification"`
	Validation            *RMHPriceEvaluation `json:"validation,omitempty"`
	Product               *ProductConsultant  `json:"product,omitempty"`
}

type PrintSkippedItem struct {
	ItemID      UUID    `json:"item_id"`
	LevelName   string  `json:"level_name"`
	Barcode     *string `json:"barcode"`
	SapCode     *string `json:"sap_code"`
	Description string  `json:"description"`
	Quantity    int     `json:"quantity"`
	Reason      string  `json:"reason"`
}

type PrintPreviewResponse struct {
	Scope                  string             `json:"scope"`
	TargetID               UUID               `json:"target_id"`
	Items                  []PrintPreviewItem `json:"items"`
	SkippedItems           []PrintSkippedItem `json:"skipped_items,omitempty"`
	TotalLabels            int                `json:"total_labels"`
	RequiresCertification  bool               `json:"requires_certification"`
	PendingCertificationID []UUID             `json:"pending_certification_ids"`
}

type PrintExecuteResponse struct {
	ZPL            string             `json:"zpl"`
	TotalLabels    int                `json:"total_labels"`
	CertifiedCount int                `json:"certified_count"`
	SkippedItems   []PrintSkippedItem `json:"skipped_items,omitempty"`
}

type PrintConflictError struct {
	Message      string             `json:"error"`
	PendingItems []PrintPreviewItem `json:"pending_items"`
}

func (e *PrintConflictError) Error() string {
	return e.Message
}

type OnDemandConflictError struct {
	Message       string              `json:"error"`
	RecordedStock float64             `json:"recorded_stock"`
	Product       ProductConsultant   `json:"product"`
	Validation    *RMHPriceEvaluation `json:"validation,omitempty"`
}

func (e *OnDemandConflictError) Error() string {
	return e.Message
}

type OnDemandPrintResponse struct {
	ZPL           string              `json:"zpl"`
	Product       ProductConsultant   `json:"product"`
	RecordedStock float64             `json:"recorded_stock"`
	Certified     bool                `json:"certified"`
	Validation    *RMHPriceEvaluation `json:"validation,omitempty"`
}
