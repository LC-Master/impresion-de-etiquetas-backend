IF OBJECT_ID(N'dbo.price_alerts', N'U') IS NOT NULL
BEGIN
    DROP TABLE dbo.price_alerts;
END;

IF OBJECT_ID(N'dbo.print_settings', N'U') IS NOT NULL
BEGIN
    DROP TABLE dbo.print_settings;
END;

IF OBJECT_ID(N'dbo.printed_items', N'U') IS NOT NULL
BEGIN
    DROP TABLE dbo.printed_items;
END;
