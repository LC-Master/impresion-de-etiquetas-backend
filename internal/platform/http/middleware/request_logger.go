package middleware

import (
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
	echomw "github.com/labstack/echo/v5/middleware"
)

func RequestLogger() echo.MiddlewareFunc {
	cfg := echomw.RequestLoggerConfig{
		LogMethod:       true,
		LogURIPath:      true,
		LogRoutePath:    true,
		LogStatus:       true,
		LogLatency:      true,
		LogRemoteIP:     true,
		LogUserAgent:    true,
		LogResponseSize: true,
		HandleError:     true,
		LogValuesFunc: func(c *echo.Context, v echomw.RequestLoggerValues) error {
			status := v.Status
			level := slog.LevelInfo
			switch {
			case status >= http.StatusInternalServerError || (v.Error != nil && status == 0):
				level = slog.LevelError
			case status >= http.StatusBadRequest:
				level = slog.LevelWarn
			}

			attrs := []slog.Attr{
				slog.String("method", v.Method),
				slog.String("path", v.URIPath),
				slog.String("route", v.RoutePath),
				slog.Int("status", status),
				slog.Float64("latency_ms", float64(v.Latency.Microseconds())/1000.0),
				slog.String("ip", v.RemoteIP),
				slog.Int64("response_size", v.ResponseSize),
				slog.String("user_agent", v.UserAgent),
			}

			if userID, ok := GetUserID(c); ok {
				attrs = append(attrs, slog.String("user_id", userID.String()))
			}
			if v.Error != nil {
				attrs = append(attrs, slog.String("error", v.Error.Error()))
			}

			slog.Default().LogAttrs(c.Request().Context(), level, "http_request", attrs...)
			return nil
		},
	}

	mw, err := cfg.ToMiddleware()
	if err != nil {
		return echomw.RequestLogger()
	}
	return mw
}
