package alerts

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Message is one notification. Level is urgent, normal or summary;
// subscribers pick which levels they get.
type Message struct {
	Level string `json:"level"`
	Title string `json:"title"`
	Body  string `json:"body"`
	Link  string `json:"link"`
	Tag   string `json:"tag"` // the same tag replaces an earlier notification
	// alert is the open alert the message reports, marked notified once a
	// channel takes the message (MarkSent); 0 for summaries and closing notes.
	alert int64
}

// repeatUrgent is how often an urgent problem that stays open is sent again.
const repeatUrgent = 6 * time.Hour

// Open is an alert as stored.
type Open struct {
	Alert
	ID         int64      `json:"id"`
	OpenedAt   time.Time  `json:"opened_at"`
	SeenAt     time.Time  `json:"seen_at"`
	ResolvedAt *time.Time `json:"resolved_at"`
}

// Sync records the problems found now: new ones open, gone ones close.
// It returns what to send. Two processes syncing at once take turns.
func Sync(ctx context.Context, pool *pgxpool.Pool, found []Alert, now time.Time) ([]Message, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('wera admin alerts'))`); err != nil {
		return nil, err
	}
	type row struct {
		id       int64
		level    string
		title    string
		opened   time.Time
		notified *time.Time
	}
	open := map[string]row{}
	rows, err := tx.Query(ctx, `SELECT id, key, level, title, opened_at, notified_at FROM admin_alerts WHERE resolved_at IS NULL`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var r row
		var key string
		if err := rows.Scan(&r.id, &key, &r.level, &r.title, &r.opened, &r.notified); err != nil {
			rows.Close()
			return nil, err
		}
		open[key] = r
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// An alert counts as notified only once a channel has taken its message
	// (MarkSent): one that could not be sent, say while this machine was
	// offline, goes again at the next check.
	var send []Message
	seen := map[string]bool{}
	for _, a := range found {
		if seen[a.Key] {
			continue
		}
		seen[a.Key] = true
		r, ok := open[a.Key]
		if !ok {
			if err := tx.QueryRow(ctx, `INSERT INTO admin_alerts (key, level, title, detail, link, opened_at, seen_at)
				VALUES ($1, $2, $3, $4, $5, $6, $6) RETURNING id`, a.Key, a.Level, a.Title, a.Detail, a.Link, now).Scan(&r.id); err != nil {
				return nil, fmt.Errorf("open alert: %w", err)
			}
		} else if _, err := tx.Exec(ctx, `UPDATE admin_alerts SET level = $2, title = $3, detail = $4, link = $5, seen_at = $6 WHERE id = $1`,
			r.id, a.Level, a.Title, a.Detail, a.Link, now); err != nil {
			return nil, fmt.Errorf("update alert: %w", err)
		}
		if a.Level == Info {
			continue
		}
		escalated := ok && a.Level == Urgent && r.level != Urgent
		switch {
		case !ok || r.notified == nil || escalated:
			send = append(send, Message{Level: a.Level, Title: a.Title, Body: a.Detail, Link: a.Link, Tag: a.Key, alert: r.id})
		case a.Level == Urgent && now.Sub(*r.notified) >= repeatUrgent:
			send = append(send, Message{Level: Urgent, Title: "Still: " + a.Title, Body: a.Detail, Link: a.Link, Tag: a.Key, alert: r.id})
		}
	}
	for key, r := range open {
		if seen[key] {
			continue
		}
		if _, err := tx.Exec(ctx, `UPDATE admin_alerts SET resolved_at = $2 WHERE id = $1`, r.id, now); err != nil {
			return nil, fmt.Errorf("resolve alert: %w", err)
		}
		if r.level == Urgent {
			// Never notified means every send failed: this note is the
			// first the admins hear of it, so it says so.
			body := "Lasted " + lasted(now.Sub(r.opened)) + "."
			if r.notified == nil {
				body += " The alert could not be sent when it started."
			}
			send = append(send, Message{Level: Normal, Title: "Resolved: " + r.title, Body: body, Tag: key})
		}
	}
	return send, tx.Commit(ctx)
}

// MarkSent records that a channel took the message's alert.
func MarkSent(ctx context.Context, pool *pgxpool.Pool, m Message, at time.Time) error {
	if m.alert == 0 {
		return nil
	}
	_, err := pool.Exec(ctx, `UPDATE admin_alerts SET notified_at = $2 WHERE id = $1`, m.alert, at)
	return err
}

// lasted reads a problem's length: "4m", "2h 20m", "3h".
func lasted(d time.Duration) string {
	m := int(d.Round(time.Minute).Minutes())
	switch {
	case m < 1:
		return "under a minute"
	case m < 60:
		return fmt.Sprintf("%dm", m)
	case m%60 == 0:
		return fmt.Sprintf("%dh", m/60)
	}
	return fmt.Sprintf("%dh %dm", m/60, m%60)
}

// List returns the open alerts, most serious first, then the ones that
// closed in the last week.
func List(ctx context.Context, pool *pgxpool.Pool) (open, recent []Open, err error) {
	rows, err := pool.Query(ctx, `
		SELECT id, key, level, title, detail, link, opened_at, seen_at, resolved_at FROM admin_alerts
		WHERE resolved_at IS NULL OR resolved_at > now() - interval '7 days'
		ORDER BY resolved_at IS NOT NULL, CASE level WHEN 'urgent' THEN 0 WHEN 'normal' THEN 1 ELSE 2 END,
		         coalesce(resolved_at, opened_at) DESC
		LIMIT 200`)
	if err != nil {
		return nil, nil, err
	}
	all, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Open, error) {
		var o Open
		err := r.Scan(&o.ID, &o.Key, &o.Level, &o.Title, &o.Detail, &o.Link, &o.OpenedAt, &o.SeenAt, &o.ResolvedAt)
		return o, err
	})
	if err != nil {
		return nil, nil, err
	}
	open, recent = []Open{}, []Open{}
	for _, o := range all {
		if o.ResolvedAt == nil {
			open = append(open, o)
		} else {
			recent = append(recent, o)
		}
	}
	return open, recent, nil
}

// Summary is the quiet daily message: the day in numbers.
func Summary(ctx context.Context, pool *pgxpool.Pool, capUSD float64) (Message, error) {
	var signups, active, newJobs, openAlerts int64
	var spend float64
	err := pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM users WHERE created_at > now() - interval '24 hours'),
		       (SELECT count(*) FROM users WHERE last_seen_at > now() - interval '24 hours'),
		       (SELECT count(*) FROM jobs WHERE first_seen_at > now() - interval '24 hours'),
		       (coalesce((SELECT sum(cost_usd) FROM analyses WHERE created_at >= date_trunc('month', now())), 0)
		      + coalesce((SELECT sum(cost_usd) FROM llm_usage WHERE created_at >= date_trunc('month', now())), 0))::float8,
		       (SELECT count(*) FROM admin_alerts WHERE resolved_at IS NULL AND level <> 'info')`).
		Scan(&signups, &active, &newJobs, &spend, &openAlerts)
	if err != nil {
		return Message{}, err
	}
	body := fmt.Sprintf("%s, %d active, %s. AI spend $%.2f", plural(signups, "sign-up"), active, plural(newJobs, "new job"), spend)
	if capUSD > 0 {
		body += fmt.Sprintf(" of $%.0f", capUSD)
	}
	body += " this month."
	if openAlerts > 0 {
		body += " " + plural(openAlerts, "open alert") + "."
	}
	return Message{Level: "summary", Title: "Wera today", Body: body, Link: "/", Tag: "summary"}, nil
}

// claimSummary reports whether today's summary is still to send, and marks it sent.
func claimSummary(ctx context.Context, pool *pgxpool.Pool, day time.Time) (bool, error) {
	tag, err := pool.Exec(ctx, `INSERT INTO admin_alert_summaries (day) VALUES ($1) ON CONFLICT DO NOTHING`, day.Format("2006-01-02"))
	return tag.RowsAffected() == 1, err
}
