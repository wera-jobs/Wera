// Package logx adjusts what the services' logs call a problem.
package logx

import (
	"context"
	"errors"
	"log/slog"
)

// CanceledIsInfo logs a warning or error whose error is context.Canceled
// at INFO: a canceled context means a client went away or the service is
// stopping, which needs nobody's attention. Deadlines still count.
func CanceledIsInfo(l *slog.Logger) *slog.Logger {
	return slog.New(canceledHandler{l.Handler()})
}

type canceledHandler struct{ slog.Handler }

func (h canceledHandler) Handle(ctx context.Context, r slog.Record) error {
	if r.Level > slog.LevelInfo && canceled(r) {
		quiet := slog.NewRecord(r.Time, slog.LevelInfo, r.Message, r.PC)
		r.Attrs(func(a slog.Attr) bool {
			quiet.AddAttrs(a)
			return true
		})
		r = quiet
	}
	return h.Handler.Handle(ctx, r)
}

func (h canceledHandler) WithAttrs(as []slog.Attr) slog.Handler {
	return canceledHandler{h.Handler.WithAttrs(as)}
}

func (h canceledHandler) WithGroup(name string) slog.Handler {
	return canceledHandler{h.Handler.WithGroup(name)}
}

func canceled(r slog.Record) bool {
	found := false
	r.Attrs(func(a slog.Attr) bool {
		if err, ok := a.Value.Any().(error); ok && errors.Is(err, context.Canceled) {
			found = true
		}
		return !found
	})
	return found
}
