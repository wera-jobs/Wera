package alerts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Sender delivers messages to the admins' phones.
type Sender struct {
	Pool     *pgxpool.Pool
	Log      *slog.Logger
	HTTP     *http.Client
	VAPID    *VAPID // nil: no Web Push
	NtfyURL  string // a private ntfy topic, e.g. https://ntfy.sh/<random>; "" for none
	NtfyAuth string // an ntfy access token, if the topic needs one
	AdminURL string // the console's address, for links in ntfy (Web Push links are relative)
}

// SenderFromEnv reads VAPID_PUBLIC_KEY, VAPID_PRIVATE_KEY, VAPID_SUBJECT,
// NTFY_URL, NTFY_TOKEN and ADMIN_URL.
func SenderFromEnv(pool *pgxpool.Pool, log *slog.Logger) (*Sender, error) {
	s := &Sender{
		Pool: pool, Log: log, HTTP: &http.Client{Timeout: 20 * time.Second},
		NtfyURL:  strings.TrimSpace(os.Getenv("NTFY_URL")),
		NtfyAuth: strings.TrimSpace(os.Getenv("NTFY_TOKEN")),
		AdminURL: strings.TrimRight(strings.TrimSpace(os.Getenv("ADMIN_URL")), "/"),
	}
	v, err := VAPIDFromEnv()
	if err != nil {
		return nil, err
	}
	s.VAPID = v
	return s, nil
}

// VAPIDFromEnv reads VAPID_PUBLIC_KEY, VAPID_PRIVATE_KEY and VAPID_SUBJECT:
// nil when no keys are set.
func VAPIDFromEnv() (*VAPID, error) {
	pub, priv := os.Getenv("VAPID_PUBLIC_KEY"), os.Getenv("VAPID_PRIVATE_KEY")
	if pub == "" && priv == "" {
		return nil, nil
	}
	subject := strings.TrimSpace(os.Getenv("VAPID_SUBJECT"))
	if subject == "" {
		subject = "https://www.wera-jobs.com"
	}
	return ParseVAPID(pub, priv, subject)
}

// Channels names the ways messages go out, for the console.
func (s *Sender) Channels() []string {
	var out []string
	if s != nil && s.VAPID != nil {
		out = append(out, "webpush")
	}
	if s != nil && s.NtfyURL != "" {
		out = append(out, "ntfy")
	}
	return out
}

// Send delivers a message on every channel. With onlyUser set, Web Push
// goes to that admin's devices only (a test). It returns how many devices
// or topics took it.
func (s *Sender) Send(ctx context.Context, m Message, onlyUser int64) (int, error) {
	var sent int
	var errs []error
	if s.NtfyURL != "" {
		if err := s.ntfy(ctx, m); err != nil {
			errs = append(errs, fmt.Errorf("ntfy: %w", err))
		} else {
			sent++
		}
	}
	if s.VAPID != nil {
		n, err := s.webPush(ctx, m, onlyUser)
		sent += n
		if err != nil {
			errs = append(errs, err)
		}
	}
	return sent, errors.Join(errs...)
}

func (s *Sender) ntfy(ctx context.Context, m Message) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.NtfyURL, strings.NewReader(m.Body))
	if err != nil {
		return err
	}
	req.Header.Set("Title", m.Title)
	priority, tags := "3", ""
	switch {
	case m.Level == Urgent:
		priority, tags = "5", "rotating_light"
	case m.Level == "summary":
		priority = "2"
	case strings.HasPrefix(m.Title, "Resolved: "):
		priority, tags = "2", "white_check_mark"
	}
	req.Header.Set("Priority", priority)
	if tags != "" {
		req.Header.Set("Tags", tags)
	}
	if s.AdminURL != "" && m.Link != "" {
		req.Header.Set("Click", s.AdminURL+m.Link)
	}
	if s.NtfyAuth != "" {
		req.Header.Set("Authorization", "Bearer "+s.NtfyAuth)
	}
	res, err := s.HTTP.Do(req)
	if err != nil {
		// The topic in the URL works as a password: keep it out of logs.
		var u *url.Error
		if errors.As(err, &u) {
			return fmt.Errorf("%s: %w", u.Op, u.Err)
		}
		return err
	}
	res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("%s", res.Status)
	}
	return nil
}

func (s *Sender) webPush(ctx context.Context, m Message, onlyUser int64) (int, error) {
	subs, err := Subscriptions(ctx, s.Pool, onlyUser)
	if err != nil {
		return 0, fmt.Errorf("web push subscriptions: %w", err)
	}
	level := m.Level
	if strings.HasPrefix(m.Title, "Resolved: ") {
		level = Normal
	}
	urgency := map[string]string{Urgent: "high", Normal: "normal", "summary": "low"}[m.Level]
	if urgency == "" {
		urgency = "normal"
	}
	payload, _ := json.Marshal(m)
	var sent int
	var errs []error
	for _, sub := range subs {
		if onlyUser == 0 && !slices.Contains(sub.Levels, level) {
			continue
		}
		err := s.VAPID.push(ctx, s.HTTP, sub, payload, urgency, time.Now())
		switch {
		case errors.Is(err, ErrGone):
			_, _ = s.Pool.Exec(ctx, `DELETE FROM admin_push_subscriptions WHERE id = $1`, sub.ID)
			s.Log.Info("push subscription expired; removed", "subscription", sub.ID)
		case err != nil:
			_, _ = s.Pool.Exec(ctx, `UPDATE admin_push_subscriptions SET failures = failures + 1 WHERE id = $1`, sub.ID)
			errs = append(errs, fmt.Errorf("web push %d: %w", sub.ID, err))
		default:
			sent++
			_, _ = s.Pool.Exec(ctx, `UPDATE admin_push_subscriptions SET failures = 0, last_ok_at = now() WHERE id = $1`, sub.ID)
		}
	}
	return sent, errors.Join(errs...)
}

// Subscriptions lists push subscriptions: one admin's, or (userID 0)
// every admin's.
func Subscriptions(ctx context.Context, pool *pgxpool.Pool, userID int64) ([]Subscription, error) {
	rows, err := pool.Query(ctx, `
		SELECT s.id, s.endpoint, s.p256dh, s.auth, s.levels, s.device FROM admin_push_subscriptions s
		JOIN users u ON u.id = s.user_id AND u.is_admin
		WHERE $1 = 0 OR s.user_id = $1 ORDER BY s.id`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Subscription, error) {
		var s Subscription
		err := r.Scan(&s.ID, &s.Endpoint, &s.P256dh, &s.Auth, &s.Levels, &s.Device)
		return s, err
	})
}

// Subscribe saves (or updates) a device's subscription.
func Subscribe(ctx context.Context, pool *pgxpool.Pool, userID int64, sub Subscription) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO admin_push_subscriptions (user_id, endpoint, p256dh, auth, levels, device) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (endpoint) DO UPDATE SET user_id = $1, p256dh = $3, auth = $4, levels = $5, device = $6, failures = 0`,
		userID, sub.Endpoint, sub.P256dh, sub.Auth, sub.Levels, sub.Device)
	return err
}

// Unsubscribe removes one of the admin's devices.
func Unsubscribe(ctx context.Context, pool *pgxpool.Pool, userID int64, endpoint string) error {
	_, err := pool.Exec(ctx, `DELETE FROM admin_push_subscriptions WHERE user_id = $1 AND endpoint = $2`, userID, endpoint)
	return err
}

// Watch checks every five minutes until ctx ends, and sends the daily
// summary once after 08:00 in zone.
func Watch(ctx context.Context, c *Checker, s *Sender, zone *time.Location) {
	tick := time.NewTicker(5 * time.Minute)
	defer tick.Stop()
	for {
		now := time.Now()
		found, err := c.Check(ctx, now)
		if err != nil {
			c.Log.Warn("alert checks failed", "err", err)
		}
		msgs, err := Sync(ctx, c.Pool, found, now)
		if err != nil {
			c.Log.Error("saving alerts failed", "err", err)
		}
		if local := now.In(zone); local.Hour() >= 8 {
			if due, err := claimSummary(ctx, c.Pool, local); err != nil {
				c.Log.Warn("daily summary check failed", "err", err)
			} else if due {
				if m, err := Summary(ctx, c.Pool, c.Cfg.MonthlyCapUSD); err != nil {
					c.Log.Warn("daily summary failed", "err", err)
				} else {
					msgs = append(msgs, m)
				}
			}
		}
		for _, m := range msgs {
			n, err := s.Send(ctx, m, 0)
			if err != nil {
				c.Log.Warn("sending an alert failed", "title", m.Title, "err", err)
			}
			// Sent when a channel took it, or there is none to take it;
			// otherwise it goes again at the next check.
			if err == nil || n > 0 {
				if err := MarkSent(ctx, c.Pool, m, now); err != nil {
					c.Log.Warn("recording a sent alert failed", "title", m.Title, "err", err)
				}
			}
		}
		if len(msgs) > 0 {
			c.Log.Info("alerts sent", "count", len(msgs))
		}
		// The per-minute request totals only feed the 10-minute rate.
		_, _ = c.Pool.Exec(ctx, `DELETE FROM api_minutes WHERE minute < now() - interval '2 days'`)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
