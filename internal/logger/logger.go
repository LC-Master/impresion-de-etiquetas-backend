package logger

import (
	"io"
	"log/slog"
	"os"

	"github.com/lc-Master/impresion-etiquetas/internal/config"
	"gopkg.in/natefinch/lumberjack.v2"
)

func Init(cfg config.LogConfig) *slog.Logger {
	fileWriter := &lumberjack.Logger{
		Filename:   cfg.FileName,
		MaxSize:    cfg.MaxSizeMB,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   cfg.Compress,
	}

	multiWriter := io.MultiWriter(os.Stdout, fileWriter)

	handler := slog.NewJSONHandler(multiWriter, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})

	l := slog.New(handler)
	slog.SetDefault(l)

	return l
}
