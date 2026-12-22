package services

import (
	"context"
	"log/slog"
	"strconv"
	"strings"
	"time"
)

type DailyAuditCron struct {
	audit    RMHAuditService
	reloadCh chan struct{}
}

func NewDailyAuditCron(audit RMHAuditService) *DailyAuditCron {
	c := &DailyAuditCron{
		audit:    audit,
		reloadCh: make(chan struct{}, 1),
	}
	audit.SetScheduleUpdateHook(c.NotifyScheduleUpdated)
	return c
}

func (c *DailyAuditCron) NotifyScheduleUpdated() {
	select {
	case c.reloadCh <- struct{}{}:
	default:
	}
}

func (c *DailyAuditCron) Start(ctx context.Context) {
	go c.loop(ctx)
}

func (c *DailyAuditCron) loop(ctx context.Context) {
	loc, err := time.LoadLocation("America/Caracas")
	if err != nil {
		loc = time.FixedZone("VET", -4*3600)
	}

	for {
		hour, minute := c.resolveCronTime(ctx)
		now := time.Now().In(loc)
		next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, loc)
		if !next.After(now) {
			next = next.AddDate(0, 0, 1)
		}

		wait := time.Until(next)
		slog.Info("daily RMH audit cron scheduled", "next_run", next.Format(time.RFC3339), "wait", wait.String())

		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			slog.Info("daily RMH audit cron stopped")
			return
		case <-c.reloadCh:
			timer.Stop()
			continue
		case <-timer.C:
			runCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
			summary, err := c.audit.RunDailyAudit(runCtx)
			cancel()
			if err != nil {
				slog.Error("daily RMH audit cron execution failed", "error", err)
			} else {
				slog.Info("daily RMH audit cron finished",
					"run_id", summary.RunID.String(),
					"total_alerts", summary.TotalAlerts,
				)
			}
		}
	}
}

func (c *DailyAuditCron) resolveCronTime(ctx context.Context) (int, int) {
	settingsCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	settings, err := c.audit.GetPrintSettings(settingsCtx)
	if err != nil || settings == nil {
		return 7, 0
	}

	parts := strings.Split(strings.TrimSpace(settings.CronTime), ":")
	if len(parts) != 2 {
		return 7, 0
	}
	h, errH := strconv.Atoi(parts[0])
	m, errM := strconv.Atoi(parts[1])
	if errH != nil || errM != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 7, 0
	}
	return h, m
}
