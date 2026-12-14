package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const (
	serviceName        = "ImpresionEtiquetasPrintAgent"
	serviceDisplayName = "Impresion Etiquetas Print Agent"
	serviceDescription = "Agente local de impresion ZPL para impresoras Zebra"
)

type printAgentService struct {
	logger *slog.Logger
}

func (s *printAgentService) Execute(args []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	changes <- svc.Status{State: svc.StartPending}

	srv := newHTTPServer(resolveAddr(), s.logger)
	errCh := make(chan error, 1)

	go func() {
		s.logger.Info("servicio de impresion iniciado", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	changes <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}

	for {
		select {
		case err := <-errCh:
			s.logger.Error("error critico en servidor http del servicio", "error", err)
			changes <- svc.Status{State: svc.StopPending}
			return false, 1
		case c := <-r:
			switch c.Cmd {
			case svc.Interrogate:
				changes <- c.CurrentStatus
			case svc.Stop, svc.Shutdown:
				s.logger.Info("deteniendo servicio de impresion", "cmd", c.Cmd)
				changes <- svc.Status{State: svc.StopPending}
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				if err := srv.Shutdown(ctx); err != nil {
					s.logger.Error("error cerrando servidor http", "error", err)
				}
				cancel()
				return false, 0
			}
		}
	}
}

func runService(logger *slog.Logger) error {
	return svc.Run(serviceName, &printAgentService{logger: logger})
}

func installAndStartService(logger *slog.Logger) error {
	if !isElevated() {
		if err := runElevated(); err != nil {
			return fmt.Errorf("se requieren permisos de administrador: %w", err)
		}
		os.Exit(0)
	}

	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	exePath, err = filepath.Abs(exePath)
	if err != nil {
		return err
	}

	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err == nil {
		defer s.Close()
		cfg, cfgErr := s.Config()
		if cfgErr == nil {
			cfg.StartType = mgr.StartAutomatic
			cfg.BinaryPathName = exePath
			cfg.DisplayName = serviceDisplayName
			cfg.Description = serviceDescription
			_ = s.UpdateConfig(cfg)
		}
		_ = configureRecovery(s)

		status, qErr := s.Query()
		if qErr == nil && status.State != svc.Running && status.State != svc.StartPending {
			if err := s.Start(); err != nil {
				return err
			}
			logger.Info("servicio existente iniciado", "service", serviceName)
		} else {
			logger.Info("servicio ya se encuentra en ejecucion", "service", serviceName)
		}
		return nil
	}

	s, err = m.CreateService(serviceName, exePath, mgr.Config{
		DisplayName: serviceDisplayName,
		Description: serviceDescription,
		StartType:   mgr.StartAutomatic,
	})
	if err != nil {
		return err
	}
	defer s.Close()

	_ = configureRecovery(s)

	if err := s.Start(); err != nil {
		return err
	}

	logger.Info("servicio instalado e iniciado correctamente", "service", serviceName, "exe", exePath)
	return nil
}

func configureRecovery(s *mgr.Service) error {
	actions := []mgr.RecoveryAction{
		{
			Type:  mgr.ServiceRestart,
			Delay: 5 * time.Second,
		},
		{
			Type:  mgr.ServiceRestart,
			Delay: 15 * time.Second,
		},
		{
			Type:  mgr.ServiceRestart,
			Delay: 30 * time.Second,
		},
	}
	return s.SetRecoveryActions(actions, 86400)
}

func uninstallService(logger *slog.Logger) error {
	if !isElevated() {
		if err := runElevated(); err != nil {
			return fmt.Errorf("se requieren permisos de administrador: %w", err)
		}
		os.Exit(0)
	}

	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		return fmt.Errorf("servicio %s no encontrado: %w", serviceName, err)
	}
	defer s.Close()

	status, err := s.Query()
	if err == nil && status.State != svc.Stopped {
		_, _ = s.Control(svc.Stop)
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			status, err = s.Query()
			if err != nil || status.State == svc.Stopped {
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
	}

	if err := s.Delete(); err != nil {
		return err
	}

	logger.Info("servicio desinstalado correctamente", "service", serviceName)
	return nil
}

func isElevated() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

func runElevated() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cwd, _ := os.Getwd()

	verbPtr, _ := windows.UTF16PtrFromString("runas")
	exePtr, _ := windows.UTF16PtrFromString(exe)
	argsPtr, _ := windows.UTF16PtrFromString(strings.Join(os.Args[1:], " "))
	dirPtr, _ := windows.UTF16PtrFromString(cwd)

	return windows.ShellExecute(0, verbPtr, exePtr, argsPtr, dirPtr, windows.SW_SHOWNORMAL)
}
