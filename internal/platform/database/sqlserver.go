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
	return openSQLServerConnection(
		ctx,
		BuildConnString(cfg),
		cfg.Host,
		cfg.Database,
		cfg.ConnectionTimeout,
		cfg.ReconnectionAttempts,
		false,
	)
}

func NewSQLServerRMHConnection(ctx context.Context, cfg *config.SQLServerRMHConfig) (*bun.DB, error) {
	return openSQLServerConnection(
		ctx,
		BuildRMHConnString(cfg),
		cfg.Host,
		cfg.Database,
		cfg.ConnectionTimeout,
		cfg.ReconnectionAttempts,
		true,
	)
}

func openSQLServerConnection(
	ctx context.Context,
	dsn string,
	host string,
	databaseName string,
	connectionTimeout int,
	reconnectionAttempts int,
	readOnlyPool bool,
) (*bun.DB, error) {
	attempts := reconnectionAttempts
	if attempts <= 0 {
		attempts = 1
	}

	timeout := time.Duration(connectionTimeout) * time.Second
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		sqldb, err := sql.Open("sqlserver", dsn)
		if err == nil {
			if readOnlyPool {
				sqldb.SetMaxOpenConns(10)
				sqldb.SetMaxIdleConns(5)
				sqldb.SetConnMaxLifetime(5 * time.Minute)
			}
			pingCtx, cancel := context.WithTimeout(ctx, timeout)
			err = sqldb.PingContext(pingCtx)
			cancel()
			if err == nil {
				slog.Info("connected to SQL Server", "host", host, "database", databaseName, "readonly", readOnlyPool, "attempt", attempt)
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
			"host", host,
			"database", databaseName,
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

	return nil, fmt.Errorf("failed to connect to SQL Server (%s/%s) after %d attempts: %w", host, databaseName, attempts, lastErr)
}

func BuildConnString(cfg *config.SQLServerConfig) string {
	return buildSQLServerDSN(cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database, cfg.Encrypt, cfg.TrustServerCertificate, cfg.ConnectionTimeout)
}

func BuildRMHConnString(cfg *config.SQLServerRMHConfig) string {
	return buildSQLServerDSN(cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database, cfg.Encrypt, cfg.TrustServerCertificate, cfg.ConnectionTimeout)
}

func buildSQLServerDSN(
	host string,
	port int,
	user string,
	password string,
	databaseName string,
	encrypt bool,
	trustServerCertificate bool,
	connectionTimeout int,
) string {
	u := &url.URL{
		Scheme: "sqlserver",
		User:   url.UserPassword(user, password),
		Host:   fmt.Sprintf("%s:%d", host, port),
	}

	q := u.Query()
	q.Set("database", databaseName)
	q.Set("encrypt", fmt.Sprintf("%t", encrypt))
	q.Set("TrustServerCertificate", fmt.Sprintf("%t", trustServerCertificate))
	q.Set("connection timeout", fmt.Sprintf("%d", connectionTimeout))

	u.RawQuery = q.Encode()
	return u.String()
}
