package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alexbrainman/printer"
	"golang.org/x/sys/windows/svc"
	"gopkg.in/natefinch/lumberjack.v2"
)

type printRequest struct {
	PrinterName string `json:"printer_name"`
	ZPL         string `json:"zpl"`
}

func main() {
	isService, err := svc.IsWindowsService()
	if err != nil {
		isService = false
	}

	logger, closer := initLogger(isService)
	defer closer.Close()

	if isService {
		if err := runService(logger); err != nil {
			logger.Error("error ejecutando el servicio", "error", err)
			os.Exit(1)
		}
		return
	}

	cmd := ""
	if len(os.Args) > 1 {
		cmd = strings.ToLower(strings.TrimSpace(os.Args[1]))
	}

	switch cmd {
	case "console", "run":
		srv := newHTTPServer(resolveAddr(), logger)
		logger.Info("agente de impresion iniciado en modo consola", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("error en servidor http", "error", err)
			os.Exit(1)
		}
	case "uninstall", "remove":
		if err := uninstallService(logger); err != nil {
			logger.Error("error desinstalando servicio", "error", err)
			os.Exit(1)
		}
		logger.Info("servicio desinstalado correctamente")
	default:
		if err := installAndStartService(logger); err != nil {
			logger.Error("error instalando o iniciando servicio", "error", err)
			os.Exit(1)
		}
		logger.Info("servicio instalado e iniciado correctamente")
	}
}

func resolveAddr() string {
	addr := strings.TrimSpace(os.Getenv("PRINT_AGENT_ADDR"))
	if addr == "" {
		addr = "127.0.0.1:19100"
	}
	return addr
}

func initLogger(isService bool) (*slog.Logger, io.Closer) {
	logPath := "app.log"
	if exePath, err := os.Executable(); err == nil {
		logPath = filepath.Join(filepath.Dir(exePath), "app.log")
	}

	fileWriter := &lumberjack.Logger{
		Filename:   logPath,
		MaxSize:    10,
		MaxBackups: 5,
		MaxAge:     30,
		Compress:   true,
	}

	var output io.Writer = fileWriter
	if !isService {
		output = io.MultiWriter(os.Stdout, fileWriter)
	}

	log.SetOutput(output)

	handler := slog.NewJSONHandler(output, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	l := slog.New(handler)
	slog.SetDefault(l)

	return l, fileWriter
}

func newHTTPServer(addr string, logger *slog.Logger) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", withCORS(handleHealth))
	mux.HandleFunc("/printers", withCORS(handlePrinters(logger)))
	mux.HandleFunc("/print", withCORS(handlePrint(logger)))

	return &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
}

func withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Private-Network", "true")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Método no permitido"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handlePrinters(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Método no permitido"})
			return
		}
		names, err := printer.ReadNames()
		if err != nil {
			logger.Error("error leyendo impresoras", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "No se pudieron obtener las impresoras instaladas en esta PC",
			})
			return
		}
		if names == nil {
			names = make([]string, 0)
		}
		writeJSON(w, http.StatusOK, map[string]any{"printers": names})
	}
}

func handlePrint(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Método no permitido"})
			return
		}
		var req printRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Solicitud de impresión inválida"})
			return
		}

		name := strings.TrimSpace(req.PrinterName)
		if name == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Selecciona una impresora"})
			return
		}
		if strings.TrimSpace(req.ZPL) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "El contenido ZPL está vacío"})
			return
		}

		bytesWritten, err := sendRawZPL(name, req.ZPL)
		if err != nil {
			logger.Error("error enviando impresion ZPL", "printer", name, "error", err)
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		logger.Info("impresion ZPL enviada", "printer", name, "bytes", bytesWritten)
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "ok",
			"bytes":  bytesWritten,
		})
	}
}

func sendRawZPL(printerName string, zpl string) (int, error) {
	p, err := printer.Open(printerName)
	if err != nil {
		return 0, fmt.Errorf("no se pudo abrir la impresora %s", printerName)
	}
	defer p.Close()

	if err := p.StartDocument("ZPL Print Job", "RAW"); err != nil {
		return 0, fmt.Errorf("no se pudo iniciar el documento en %s", printerName)
	}

	if err := p.StartPage(); err != nil {
		_ = p.EndDocument()
		return 0, fmt.Errorf("no se pudo iniciar la página en %s", printerName)
	}

	n, err := p.Write([]byte(zpl))
	if err != nil {
		_ = p.EndPage()
		_ = p.EndDocument()
		return 0, fmt.Errorf("error enviando datos ZPL a %s", printerName)
	}

	if err := p.EndPage(); err != nil {
		_ = p.EndDocument()
		return n, fmt.Errorf("error finalizando página en %s", printerName)
	}

	if err := p.EndDocument(); err != nil {
		return n, fmt.Errorf("error cerrando documento en %s", printerName)
	}

	return n, nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
