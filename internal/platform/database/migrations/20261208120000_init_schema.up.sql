CREATE TABLE users (
    id UUID PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    full_name VARCHAR(100) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'operator',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE aisles (
    id UUID PRIMARY KEY,
    name VARCHAR(80) NOT NULL UNIQUE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE gondolas (
    id UUID PRIMARY KEY,
    aisle_id UUID NOT NULL REFERENCES aisles(id) ON DELETE RESTRICT,
    name VARCHAR(80) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (aisle_id, name)
);

CREATE TABLE levels (
    id UUID PRIMARY KEY,
    gondola_id UUID NOT NULL REFERENCES gondolas(id) ON DELETE RESTRICT,
    name VARCHAR(80) NOT NULL,
    sort_order INT NOT NULL DEFAULT 1,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (gondola_id, name)
);

CREATE TABLE label_lists (
    id UUID PRIMARY KEY,
    aisle_id UUID NOT NULL REFERENCES aisles(id) ON DELETE RESTRICT,
    gondola_id UUID NOT NULL REFERENCES gondolas(id) ON DELETE RESTRICT,
    level_id UUID NOT NULL REFERENCES levels(id) ON DELETE RESTRICT,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'open',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE label_list_items (
    id UUID PRIMARY KEY,
    list_id UUID NOT NULL REFERENCES label_lists(id) ON DELETE CASCADE,
    barcode VARCHAR(50),
    sap_code VARCHAR(50),
    description VARCHAR(255) NOT NULL,
    quantity INT NOT NULL DEFAULT 1 CHECK (quantity > 0),
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (
        COALESCE(NULLIF(barcode, ''), NULLIF(sap_code, '')) IS NOT NULL
    )
);

CREATE TABLE print_certifications (
    id UUID PRIMARY KEY,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    list_id UUID REFERENCES label_lists(id) ON DELETE SET NULL,
    barcode VARCHAR(50),
    sap_code VARCHAR(50),
    description VARCHAR(255) NOT NULL,
    recorded_stock NUMERIC(12, 2) NOT NULL,
    printer_model VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_gondolas_aisle ON gondolas (aisle_id);
CREATE INDEX idx_levels_gondola ON levels (gondola_id, sort_order);
CREATE INDEX idx_label_lists_location ON label_lists (aisle_id, gondola_id, level_id);
CREATE INDEX idx_label_lists_user ON label_lists (user_id);
CREATE INDEX idx_label_list_items_list ON label_list_items (list_id, sort_order);
CREATE INDEX idx_print_certifications_user ON print_certifications (user_id, created_at DESC);