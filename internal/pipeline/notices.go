package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"wera/internal/alerts"
	"wera/internal/store"
)

// noticeEvery is how often notices are made between runs, so a reminder
// lands within the hour before its day starts.
const noticeEvery = time.Hour

// Pusher sends users' new notices to the devices they turned
// notifications on for (Web Push). A nil Pusher sends nothing.
type Pusher struct {
	VAPID *alerts.VAPID
	HTTP  *http.Client
}

// NewPusher returns a Pusher for the server's VAPID keys, or nil when
// none are set.
func NewPusher(v *alerts.VAPID) *Pusher {
	if v == nil {
		return nil
	}
	return &Pusher{VAPID: v, HTTP: &http.Client{Timeout: 20 * time.Second}}
}

const (
	// pushWithin is how old a notice can be and still be sent: a device
	// turned on today does not get last week's.
	pushWithin = 24 * time.Hour
	pushBatch  = 500
)

// pushPayload is what the dashboard's service worker shows.
type pushPayload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag"`
}

// noticeURL is where a notice leads in the dashboard (as the bell does).
func noticeURL(n store.PushNotice) string {
	if n.JobID != nil && n.Kind != "strong_matches" {
		return fmt.Sprintf("/jobs?job=%d", *n.JobID)
	}
	switch n.Kind {
	case "strong_matches":
		return "/"
	case "followed_company":
		return "/jobs"
	}
	return "/tracker"
}

// Send pushes the notices not sent yet and marks them sent. A device the
// browser dropped is removed; one that fails is retried with the next
// notice, not this one.
func (p *Pusher) Send(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger) (int, error) {
	if p == nil {
		return 0, nil
	}
	notices, err := store.NoticesToPush(ctx, pool, time.Now().Add(-pushWithin), pushBatch)
	if err != nil || len(notices) == 0 {
		return 0, err
	}
	sent := 0
	ids := make([]int64, 0, len(notices))
	for _, n := range notices {
		ids = append(ids, n.ID)
		urgency := "normal"
		if n.Kind == "reminder" {
			urgency = "high"
		}
		// One tag per kind: a newer notice of the kind replaces the older one on the device.
		payload, _ := json.Marshal(pushPayload{Title: n.Title, Body: n.Body, URL: noticeURL(n), Tag: n.Kind})
		for _, s := range n.Subs {
			err := p.VAPID.Push(ctx, p.HTTP, s.Endpoint, s.P256dh, s.Auth, payload, urgency)
			gone := errors.Is(err, alerts.ErrGone)
			if err != nil && !gone {
				log.Warn("push to a device failed", "user", n.UserID, "subscription", s.ID, "err", err)
			}
			if rerr := store.PushResult(ctx, pool, s.ID, err == nil, gone); rerr != nil {
				log.Warn("recording a push failed", "err", rerr)
			}
			if err == nil {
				sent++
			}
		}
	}
	return sent, store.MarkPushed(ctx, pool, ids)
}

// MakeNotices creates the in-app notices due now (see
// store.MakeNotifications) and pushes new ones to users' devices;
// failures are logged, never fatal.
func MakeNotices(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger, push *Pusher) {
	n, err := store.MakeNotifications(ctx, pool, time.Now())
	if err != nil {
		log.Warn("making notifications failed", "err", err)
		return
	}
	if n > 0 {
		log.Info("notifications made", "count", n)
	}
	sent, err := push.Send(ctx, pool, log)
	if err != nil {
		log.Warn("pushing notifications failed", "err", err)
	}
	if sent > 0 {
		log.Info("notifications pushed", "count", sent)
	}
}

// KeepNotices makes notices now and every noticeEvery until ctx ends.
func KeepNotices(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger, push *Pusher) {
	for {
		MakeNotices(ctx, pool, log, push)
		select {
		case <-ctx.Done():
			return
		case <-time.After(noticeEvery):
		}
	}
}
