package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alexbrainman/printer"
	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/config"
	"github.com/lc-Master/impresion-etiquetas/internal/logger"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/database"
)

func printZPL(printerName string, zpl string) error {
	if len(zpl) == 0 {
		return errors.New("el contenido ZPL está vacío")
	}

	p, err := printer.Open(printerName)
	if err != nil {
		return err
	}
	defer p.Close()

	if err := p.StartDocument("ZPL Print Job", "RAW"); err != nil {
		return err
	}
	defer p.EndDocument()

	if err := p.StartPage(); err != nil {
		return err
	}
	defer p.EndPage()

	_, err = p.Write([]byte(zpl))
	return err
}

func main() {

	config, err := config.Load()

	if err != nil {
		log.Fatal("failed to load config", "error", err)
	}

	logger.Init(config.LogConfig)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.NewSQLServerConnection(ctx, &config.SQLServerConfig)
	if err != nil {
		slog.Error("failed to initialize database connection", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("failed to close database connection", "error", err)
		} else {
			slog.Info("database connection closed")
		}
	}()

	e := echo.New()

	e.GET("/print", func(c *echo.Context) error {
		zpl := `^XA
^CI28
^PW400
^LL240

^FO28,10^A0N,22,21^FB348,2,2,L,0^FDCREMA HIDRATANTE FACIAL 500ML^FS
^FO28,58^GB348,1,1^FS

^FO28,68^A0N,30,26^FD$^FS
^FO50,63^A0N,66,56^FD12.50^FS

^FO218,66^A0N,19,18^FB158,1,0,R,0^FDREF Bs. 625,00^FS
^FO218,88^A0N,17,16^FB158,1,0,R,0^FDIVA INCLUIDO^FS
^FO218,109^A0N,17,16^FB158,1,0,R,0^FDSKU: 0048291^FS

^FO28,134^GB348,2,2^FS

^FO28,144^BY2,2,42^BCN,42,N,N,N,A^FD759123456789^FS
^FO28,191^A0N,16,16^FB202,1,0,C,0^FD759123456789^FS

^FO238,144^GB138,64,2^FS
^FO238,144^GB138,22,22^FS
^FO238,148^FR^A0N,16,16^FB138,1,0,C,0^FDPVP FINAL^FS
^FO245,170^A0N,14,14^FDCONT:^FS
^FO245,170^A0N,14,14^FB124,1,0,R,0^FD500 ML^FS
^FO245,187^GB124,1,1^FS
^FO245,191^A0N,14,14^FDACT:^FS
^FO245,191^A0N,14,14^FB124,1,0,R,0^FD08/12/2026^FS
^XZ`
		if err := printZPL("ZDesigner ZT230-200dpi ZPL", zpl); err != nil {
			return c.JSON(http.StatusBadRequest, err)
		}

		return c.JSON(http.StatusOK, "impresion realizada")
	})

	e.GET("/printers", func(c *echo.Context) error {
		names, err := printer.ReadNames()
		if err != nil {
			return c.JSON(http.StatusBadRequest, err)
		}
		return c.JSON(http.StatusOK, names)
	})

	sc := echo.StartConfig{
		Address:         fmt.Sprintf(":%s", config.Port),
		GracefulTimeout: 10 * time.Second,
		OnShutdownError: func(err error) {
			slog.Error("failed to shutdown server gracefully", "error", err)
		},
	}

	if err := sc.Start(ctx, e); err != nil {
		slog.Error("server stopped with error", "error", err)
		os.Exit(1)
	}

	slog.Info("server shutdown completed")
}
