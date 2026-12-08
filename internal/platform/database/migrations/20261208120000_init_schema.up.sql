CREATE TABLE users (
    id UNIQUEIDENTIFIER PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    full_name VARCHAR(100) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'operator',
    is_active BIT NOT NULL DEFAULT 1,
    created_at DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    updated_at DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET()
);

CREATE TABLE aisles (
    id UNIQUEIDENTIFIER PRIMARY KEY,
    name VARCHAR(80) NOT NULL UNIQUE,
    is_active BIT NOT NULL DEFAULT 1,
    created_at DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET()
);

CREATE TABLE gondolas (
    id UNIQUEIDENTIFIER PRIMARY KEY,
    aisle_id UNIQUEIDENTIFIER NOT NULL REFERENCES aisles(id) ON DELETE NO ACTION,
    name VARCHAR(80) NOT NULL,
    is_active BIT NOT NULL DEFAULT 1,
    created_at DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    UNIQUE (aisle_id, name)
);

CREATE TABLE levels (
    id UNIQUEIDENTIFIER PRIMARY KEY,
    gondola_id UNIQUEIDENTIFIER NOT NULL REFERENCES gondolas(id) ON DELETE NO ACTION,
    name VARCHAR(80) NOT NULL,
    sort_order INT NOT NULL DEFAULT 1,
    is_active BIT NOT NULL DEFAULT 1,
    created_at DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    UNIQUE (gondola_id, name)
);

CREATE TABLE label_lists (
    id UNIQUEIDENTIFIER PRIMARY KEY,
    aisle_id UNIQUEIDENTIFIER NOT NULL REFERENCES aisles(id) ON DELETE NO ACTION,
    gondola_id UNIQUEIDENTIFIER NOT NULL REFERENCES gondolas(id) ON DELETE NO ACTION,
    level_id UNIQUEIDENTIFIER NOT NULL REFERENCES levels(id) ON DELETE NO ACTION,
    user_id UNIQUEIDENTIFIER REFERENCES users(id) ON DELETE SET NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'open',
    created_at DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    updated_at DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET()
);

CREATE TABLE label_list_items (
    id UNIQUEIDENTIFIER PRIMARY KEY,
    list_id UNIQUEIDENTIFIER NOT NULL REFERENCES label_lists(id) ON DELETE CASCADE,
    barcode VARCHAR(50),
    sap_code VARCHAR(50),
    description VARCHAR(255) NOT NULL,
    quantity INT NOT NULL DEFAULT 1 CHECK (quantity > 0),
    sort_order INT NOT NULL DEFAULT 0,
    created_at DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    CHECK (
        COALESCE(NULLIF(barcode, ''), NULLIF(sap_code, '')) IS NOT NULL
    )
);

CREATE TABLE print_certifications (
    id UNIQUEIDENTIFIER PRIMARY KEY,
    user_id UNIQUEIDENTIFIER REFERENCES users(id) ON DELETE SET NULL,
    list_id UNIQUEIDENTIFIER REFERENCES label_lists(id) ON DELETE SET NULL,
    barcode VARCHAR(50),
    sap_code VARCHAR(50),
    description VARCHAR(255) NOT NULL,
    recorded_stock NUMERIC(12, 2) NOT NULL,
    printer_model VARCHAR(50) NOT NULL,
    created_at DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET()
);

CREATE INDEX idx_gondolas_aisle ON gondolas (aisle_id);
CREATE INDEX idx_levels_gondola ON levels (gondola_id, sort_order);
CREATE INDEX idx_label_lists_location ON label_lists (aisle_id, gondola_id, level_id);
CREATE INDEX idx_label_lists_user ON label_lists (user_id);
CREATE INDEX idx_label_list_items_list ON label_list_items (list_id, sort_order);
CREATE INDEX idx_print_certifications_user ON print_certifications (user_id, created_at DESC);
