package http

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/http/handlers"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/http/routes"
	"github.com/lc-Master/impresion-etiquetas/internal/services"
)

type Server struct {
	echo *echo.Echo
	port string
}

func NewServer(port string, productService services.ProductService) *Server {
	e := echo.New()
	api := e.Group("/api")

	printerHandler := handlers.NewPrinterHandler()
	routes.RegisterPrinterRoutes(api, printerHandler)

	productHandler := handlers.NewProductHandler(productService)
	routes.RegisterProductRoutes(api, productHandler)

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
