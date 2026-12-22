IF OBJECT_ID(N'dbo.printed_items', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.printed_items (
        id UNIQUEIDENTIFIER NOT NULL CONSTRAINT PK_printed_items PRIMARY KEY DEFAULT NEWID(),
        ean_code NVARCHAR(64) NOT NULL CONSTRAINT DF_printed_items_ean DEFAULT N'',
        sap_code NVARCHAR(64) NOT NULL CONSTRAINT DF_printed_items_sap DEFAULT N'',
        description NVARCHAR(255) NOT NULL CONSTRAINT DF_printed_items_desc DEFAULT N'',
        price_bs DECIMAL(18, 2) NOT NULL,
        ref_price_usd DECIMAL(18, 2) NOT NULL,
        printed_at DATETIME2 NOT NULL CONSTRAINT DF_printed_items_printed_at DEFAULT SYSUTCDATETIME(),
        updated_at DATETIME2 NOT NULL CONSTRAINT DF_printed_items_updated_at DEFAULT SYSUTCDATETIME()
    );
END;

IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name = N'UX_printed_items_sap_code' AND object_id = OBJECT_ID(N'dbo.printed_items'))
BEGIN
    EXEC(N'CREATE UNIQUE INDEX UX_printed_items_sap_code ON dbo.printed_items (sap_code) WHERE sap_code <> N''''');
END;

IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name = N'IX_printed_items_ean_code' AND object_id = OBJECT_ID(N'dbo.printed_items'))
BEGIN
    EXEC(N'CREATE INDEX IX_printed_items_ean_code ON dbo.printed_items (ean_code)');
END;

IF OBJECT_ID(N'dbo.print_settings', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.print_settings (
        id INT NOT NULL CONSTRAINT PK_print_settings PRIMARY KEY CONSTRAINT CK_print_settings_singleton CHECK (id = 1),
        tolerance_mode NVARCHAR(16) NOT NULL CONSTRAINT DF_print_settings_mode DEFAULT N'amount_usd' CONSTRAINT CK_print_settings_mode CHECK (tolerance_mode IN (N'amount_usd', N'amount_bs', N'percent')),
        tolerance_value DECIMAL(18, 4) NOT NULL CONSTRAINT DF_print_settings_value DEFAULT 0.05 CONSTRAINT CK_print_settings_value CHECK (tolerance_value >= 0),
        cron_time NVARCHAR(5) NOT NULL CONSTRAINT DF_print_settings_cron DEFAULT N'07:00',
        updated_by UNIQUEIDENTIFIER NULL,
        updated_at DATETIME2 NOT NULL CONSTRAINT DF_print_settings_updated_at DEFAULT SYSUTCDATETIME()
    );
END;

IF NOT EXISTS (SELECT 1 FROM dbo.print_settings WHERE id = 1)
BEGIN
    INSERT INTO dbo.print_settings (id, tolerance_mode, tolerance_value, cron_time)
    VALUES (1, N'amount_usd', 0.05, N'07:00');
END;

IF OBJECT_ID(N'dbo.price_alerts', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.price_alerts (
        id UNIQUEIDENTIFIER NOT NULL CONSTRAINT PK_price_alerts PRIMARY KEY DEFAULT NEWID(),
        run_id UNIQUEIDENTIFIER NOT NULL,
        ean_code NVARCHAR(64) NOT NULL CONSTRAINT DF_price_alerts_ean DEFAULT N'',
        sap_code NVARCHAR(64) NOT NULL CONSTRAINT DF_price_alerts_sap DEFAULT N'',
        description NVARCHAR(255) NOT NULL CONSTRAINT DF_price_alerts_desc DEFAULT N'',
        alert_type NVARCHAR(32) NOT NULL CONSTRAINT CK_price_alerts_type CHECK (alert_type IN (N'price_drift', N'promo_expired', N'out_of_stock')),
        printed_price_bs DECIMAL(18, 2) NULL,
        current_price_bs DECIMAL(18, 2) NOT NULL CONSTRAINT DF_price_alerts_curr_bs DEFAULT 0,
        printed_ref_usd DECIMAL(18, 2) NULL,
        current_ref_usd DECIMAL(18, 2) NOT NULL CONSTRAINT DF_price_alerts_curr_usd DEFAULT 0,
        current_stock DECIMAL(18, 2) NOT NULL CONSTRAINT DF_price_alerts_stock DEFAULT 0,
        sale_end_date DATETIME2 NULL,
        status NVARCHAR(16) NOT NULL CONSTRAINT DF_price_alerts_status DEFAULT N'open' CONSTRAINT CK_price_alerts_status CHECK (status IN (N'open', N'resolved')),
        created_at DATETIME2 NOT NULL CONSTRAINT DF_price_alerts_created_at DEFAULT SYSUTCDATETIME()
    );
END;

IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name = N'IX_price_alerts_status_type' AND object_id = OBJECT_ID(N'dbo.price_alerts'))
BEGIN
    EXEC(N'CREATE INDEX IX_price_alerts_status_type ON dbo.price_alerts (status, alert_type, created_at DESC)');
END;

IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name = N'IX_price_alerts_sap_code' AND object_id = OBJECT_ID(N'dbo.price_alerts'))
BEGIN
    EXEC(N'CREATE INDEX IX_price_alerts_sap_code ON dbo.price_alerts (sap_code)');
END;

IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name = N'IX_price_alerts_ean_code' AND object_id = OBJECT_ID(N'dbo.price_alerts'))
BEGIN
    EXEC(N'CREATE INDEX IX_price_alerts_ean_code ON dbo.price_alerts (ean_code)');
END;
