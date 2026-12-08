package http

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/labstack/echo/v5"
)

type Server struct {
	echo *echo.Echo
	port string
}

func NewServer(port string) *Server {
	e := echo.New()
	h := NewHandler()
	RegisterRoutes(e, h)

	return &Server{
		echo: e,
		port: port,
	}
}

func (s *Server) Start(ctx context.Context) error {
	sc := echo.StartConfig{
		Address:         fmt.Sprintf(":%s", s.port),
		GracefulTimeout: 10 * time.Second,
		OnShutdownError: func(err error) {
			slog.Error("failed to shutdown server gracefully", "error", err)
		},
	}

	return sc.Start(ctx, s.echo)
}
