package logx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"testing"
)

func TestCanceledIsInfo(t *testing.T) {
	var buf bytes.Buffer
	log := CanceledIsInfo(slog.New(slog.NewJSONHandler(&buf, nil))).With("svc", "api")
	gone := &url.Error{Op: "Post", URL: "https://example.test", Err: context.Canceled}
	log.Error("admin overview failed", "err", fmt.Errorf("load: %w", context.Canceled))
	log.Warn("sending failed", "err", gone)
	log.Error("query timed out", "err", context.DeadlineExceeded)
	log.Error("broken", "err", errors.New("boom"))
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	want := []string{`"level":"INFO","msg":"admin overview failed"`, `"level":"INFO","msg":"sending failed"`, `"level":"ERROR","msg":"query timed out"`, `"level":"ERROR","msg":"broken"`}
	if len(lines) != len(want) {
		t.Fatalf("got %d lines: %s", len(lines), buf.String())
	}
	for i, w := range want {
		if !strings.Contains(lines[i], w) || !strings.Contains(lines[i], `"svc":"api"`) {
			t.Errorf("line %d = %s, want %s with its attributes", i, lines[i], w)
		}
	}
}
