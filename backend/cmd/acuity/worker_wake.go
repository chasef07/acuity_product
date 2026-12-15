package main

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	workerWakeChannel         = "acuity_worker_wake"
	workerWakeApplicationName = "acuity-worker-wake"
	workerWakeCheckInterval   = 15 * time.Second
	workerWakeCheckTimeout    = 5 * time.Second
	workerWakeReconnectMin    = 250 * time.Millisecond
	workerWakeReconnectMax    = 10 * time.Second
)

type workerWakeTarget interface {
	Wake()
	SetWakeListening(bool)
}

func listenForWorkerWake(
	ctx context.Context,
	databaseURL string,
	target workerWakeTarget,
	checkInterval time.Duration,
) {
	backoff := workerWakeReconnectMin
	for ctx.Err() == nil {
		listened, err := holdWorkerWakeListener(ctx, databaseURL, target, checkInterval)
		target.SetWakeListening(false)
		if ctx.Err() != nil {
			return
		}
		slog.Warn("worker_wake_listener_unavailable", "error", err)
		if listened {
			backoff = workerWakeReconnectMin
		}
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		backoff = min(backoff*2, workerWakeReconnectMax)
	}
}

func holdWorkerWakeListener(
	ctx context.Context,
	databaseURL string,
	target workerWakeTarget,
	checkInterval time.Duration,
) (bool, error) {
	config, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		return false, err
	}
	config.RuntimeParams["application_name"] = workerWakeApplicationName
	connectContext, cancel := context.WithTimeout(ctx, workerWakeCheckTimeout)
	defer cancel()
	connection, err := pgx.ConnectConfig(connectContext, config)
	if err != nil {
		return false, err
	}
	defer func() { _ = connection.Close(context.Background()) }()
	if _, err := connection.Exec(connectContext, "LISTEN "+workerWakeChannel); err != nil {
		return false, err
	}
	target.SetWakeListening(true)
	slog.Info("worker_wake_listener_connected")
	for {
		waitContext, cancelWait := context.WithTimeout(ctx, checkInterval)
		_, err := connection.WaitForNotification(waitContext)
		cancelWait()
		if err == nil {
			target.Wake()
			continue
		}
		if ctx.Err() != nil {
			return true, ctx.Err()
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			return true, err
		}
		pingContext, cancelPing := context.WithTimeout(ctx, workerWakeCheckTimeout)
		err = connection.Ping(pingContext)
		cancelPing()
		if err != nil {
			return true, err
		}
	}
}
