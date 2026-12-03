package main

import (
	"context"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"wera/internal/debugrun"
)

// runRunner serves debugging-practice test runs on a Unix socket (#351).
// It runs in its own container with no network; see deploy/runner.Dockerfile.
func runRunner(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	socket := envOr("RUNNER_SOCKET", "/run/wera-runner/runner.sock")
	slots, _ := strconv.Atoi(envOr("RUNNER_SLOTS", "2"))
	if slots < 1 {
		slots = 2
	}
	client, _ := strconv.Atoi(envOr("RUNNER_CLIENT_UID", "65532"))
	r := debugrun.NewRunner(slots)
	if w := os.Getenv("RUNNER_WORK_DIR"); w != "" {
		r.WorkDir = w
	}
	return r.Serve(ctx, socket, client)
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
