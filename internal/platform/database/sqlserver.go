package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/url"
	"time"

	_ "github.com/denisenkom/go-mssqldb"
	"github.com/lc-Master/impresion-etiquetas/internal/config"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/mssqldialect"
)

func NewSQLServerConnection(ctx context.Context, cfg *config.SQLServerConfig) (*bun.DB, error) {
	dsn := BuildConnString(cfg)

	attempts := cfg.ReconnectionAttempts
	if attempts <= 0 {
		attempts = 1
	}

	timeout := time.Duration(cfg.ConnectionTimeout) * time.Second
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		sqldb, err := sql.Open("sqlserver", dsn)
		if err == nil {
			pingCtx, cancel := context.WithTimeout(ctx, timeout)
			err = sqldb.PingContext(pingCtx)
			cancel()
			if err == nil {
				slog.Info("connected to SQL Server", "host", cfg.Host, "database", cfg.Database, "attempt", attempt)
				return bun.NewDB(sqldb, mssqldialect.New()), nil
			}
			_ = sqldb.Close()
		}

		lastErr = err
		if attempt == attempts {
			break
		}

		baseDelay := time.Second << min(attempt-1, 5)
		jitter := time.Duration(rand.Int64N(int64(baseDelay/2) + 1))
		wait := baseDelay + jitter

		slog.Warn("failed to connect to SQL Server, retrying",
			"attempt", attempt,
			"max_attempts", attempts,
			"retry_in", wait.String(),
			"error", err,
		)

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("connection cancelled: %w", ctx.Err())
		case <-time.After(wait):
		}
	}

	return nil, fmt.Errorf("failed to connect to SQL Server after %d attempts: %w", attempts, lastErr)
}

func BuildConnString(cfg *config.SQLServerConfig) string {
	u := &url.URL{
		Scheme: "sqlserver",
		User:   url.UserPassword(cfg.User, cfg.Password),
		Host:   fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
	}

	q := u.Query()
	q.Set("database", cfg.Database)
	q.Set("encrypt", fmt.Sprintf("%t", cfg.Encrypt))
	q.Set("TrustServerCertificate", fmt.Sprintf("%t", cfg.TrustServerCertificate))
	q.Set("connection timeout", fmt.Sprintf("%d", cfg.ConnectionTimeout))

	u.RawQuery = q.Encode()
	return u.String()
}
