package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Notification is an in-app notice.
type Notification struct {
	ID        int64      `json:"id"`
	Kind      string     `json:"kind"` // strong_matches | posting_closed | reminder | followed_company
	JobID     *int64     `json:"job_id"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	At        *time.Time `json:"at"` // a reminder's time, shown in the user's own zone
	CreatedAt time.Time  `json:"created_at"`
	ReadAt    *time.Time `json:"read_at"`
}

// ListNotifications returns the user's newest notices, up to limit, and
// how many are unread.
func ListNotifications(ctx context.Context, pool *pgxpool.Pool, userID int64, limit int) ([]Notification, int, error) {
	limit = normalizeLimit(limit, 30, 100)
	rows, err := pool.Query(ctx, `
		SELECT id, kind, job_id, title, body, at, created_at, read_at FROM notifications
		WHERE user_id = $1 ORDER BY created_at DESC, id DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("list notifications: %w", err)
	}
	defer rows.Close()
	out := []Notification{}
	for rows.Next() {
		var n Notification
		if err := rows.Scan(&n.ID, &n.Kind, &n.JobID, &n.Title, &n.Body, &n.At, &n.CreatedAt, &n.ReadAt); err != nil {
			return nil, 0, err
		}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var unread int
	err = pool.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL`, userID).Scan(&unread)
	return out, unread, err
}

// MarkNotificationsRead marks the given notices read, or all of the
// user's when ids is empty.
func MarkNotificationsRead(ctx context.Context, pool *pgxpool.Pool, userID int64, ids []int64) error {
	_, err := pool.Exec(ctx, `
		UPDATE notifications SET read_at = now()
		WHERE user_id = $1 AND read_at IS NULL AND (coalesce(cardinality($2::bigint[]), 0) = 0 OR id = ANY($2))`, userID, ids)
	if err != nil {
		return fmt.Errorf("mark notifications read: %w", err)
	}
	return nil
}

// upsertCounted ends a "3 new ..." notice's insert (the CTE put): one that
// is already there is updated, and comes back as unread and is pushed
// again only when its count grew. It selects how many are new or came back.
const upsertCounted = `
		  ON CONFLICT (user_id, key) DO UPDATE
		  SET title = EXCLUDED.title, body = EXCLUDED.body, job_id = EXCLUDED.job_id, count = EXCLUDED.count,
		      created_at = CASE WHEN EXCLUDED.count > notifications.count THEN EXCLUDED.created_at ELSE notifications.created_at END,
		      read_at = CASE WHEN EXCLUDED.count > notifications.count THEN NULL ELSE notifications.read_at END,
		      pushed_at = CASE WHEN EXCLUDED.count > notifications.count THEN NULL ELSE notifications.pushed_at END
		  WHERE notifications.title <> EXCLUDED.title OR notifications.body <> EXCLUDED.body
		  RETURNING created_at
		)
		SELECT count(*) FROM put WHERE created_at = $1`

// MakeNotifications creates the notices due at now, for every user, and
// returns how many it created or brought back as unread. Running it again
// changes nothing new (each notice has a key).
//
//   - strong_matches: one per user per day (UTC), "N new strong matches",
//     kept current through the day, for users with strong-match alerts on:
//     open jobs scored that day at or above their alert score, not yet
//     dealt with. It turns unread again when the count grows.
//   - posting_closed: a saved, applied or interviewing job whose posting
//     closed in the last two days.
//   - reminder: interviews and next steps due within the next day (see
//     DueReminders), on applications that aren't archived.
func MakeNotifications(ctx context.Context, pool *pgxpool.Pool, now time.Time) (int, error) {
	total := 0
	var n int
	err := pool.QueryRow(ctx, `
		WITH strong AS (
		  SELECT uj.user_id, count(*) AS n,
		         (array_agg(j.id ORDER BY a.fit_score DESC, j.id))[1] AS top_job,
		         (array_agg(j.title || ' at ' || c.name ORDER BY a.fit_score DESC, j.id))[1] AS top
		  FROM user_jobs uj
		  JOIN users u ON u.id = uj.user_id
		  JOIN analyses a ON a.id = uj.analysis_id
		  JOIN jobs j ON j.id = uj.job_id AND j.closed_at IS NULL
		  JOIN companies c ON c.id = j.company_id
		  LEFT JOIN applications ap ON ap.user_id = uj.user_id AND ap.job_id = uj.job_id
		  WHERE uj.stage = 'scored'
		    AND a.created_at >= date_trunc('day', $1::timestamptz AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'
		    AND a.created_at <= $1
		    -- Rescored after a profile edit is not new.
		    AND NOT EXISTS (SELECT 1 FROM analyses old
		                    WHERE old.user_id = uj.user_id AND old.job_id = uj.job_id AND old.kind = 'score'
		                      AND old.created_at < date_trunc('day', $1::timestamptz AT TIME ZONE 'UTC') AT TIME ZONE 'UTC')
		    AND coalesce((u.settings->'notifications'->>'strong_matches')::bool, true)
		    AND a.fit_score >= coalesce((u.settings->'notifications'->>'min_score')::int, 80)
		    AND ap.status IS NULL
		  GROUP BY uj.user_id
		), put AS (
		INSERT INTO notifications (user_id, kind, key, job_id, title, body, created_at, count)
		SELECT user_id, 'strong_matches', 'matches:' || to_char($1::timestamptz AT TIME ZONE 'UTC', 'YYYY-MM-DD'), top_job,
		       n || CASE WHEN n = 1 THEN ' new strong match' ELSE ' new strong matches' END,
		       'Best: ' || top, $1, n
		FROM strong
		`+upsertCounted, now).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("strong match notices: %w", err)
	}
	total += n

	tag, err := pool.Exec(ctx, `
		INSERT INTO notifications (user_id, kind, key, job_id, title, body, created_at)
		SELECT ap.user_id, 'posting_closed', 'closed:' || j.id, j.id,
		       'A posting you''re tracking closed', j.title || ' at ' || c.name, $1
		FROM applications ap
		JOIN jobs j ON j.id = ap.job_id JOIN companies c ON c.id = j.company_id
		WHERE ap.status IN ('saved', 'applied', 'interviewing') AND ap.archived_at IS NULL
		  AND j.closed_at > $1::timestamptz - interval '2 days' AND j.closed_at <= $1
		ON CONFLICT (user_id, key) DO NOTHING`, now)
	if err != nil {
		return total, fmt.Errorf("closed posting notices: %w", err)
	}
	total += int(tag.RowsAffected())

	err = pool.QueryRow(ctx, `
		WITH fresh AS (
		  SELECT f.user_id, c.id AS company_id, c.name, count(*) AS n,
		         (array_agg(j.id ORDER BY j.first_seen_at DESC))[1] AS top_job,
		         (array_agg(j.title ORDER BY j.first_seen_at DESC))[1] AS top
		  FROM company_follows f
		  JOIN companies c ON c.id = f.company_id
		  JOIN jobs j ON j.company_id = c.id AND j.closed_at IS NULL
		  WHERE j.first_seen_at >= date_trunc('day', $1::timestamptz AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'
		    AND j.first_seen_at <= $1 AND j.first_seen_at >= f.created_at
		  GROUP BY f.user_id, c.id, c.name
		), put AS (
		INSERT INTO notifications (user_id, kind, key, job_id, title, body, created_at, count)
		SELECT user_id, 'followed_company', 'follow:' || company_id || ':' || to_char($1::timestamptz AT TIME ZONE 'UTC', 'YYYY-MM-DD'), top_job,
		       n || CASE WHEN n = 1 THEN ' new role at ' ELSE ' new roles at ' END || name, 'Newest: ' || top, $1, n
		FROM fresh
		`+upsertCounted, now).Scan(&n)
	if err != nil {
		return total, fmt.Errorf("followed company notices: %w", err)
	}
	total += n

	due, err := DueReminders(ctx, pool, now, now.Add(24*time.Hour))
	if err != nil {
		return total, err
	}
	for _, r := range due {
		title := "Next step: " + r.What
		if r.Event {
			title = eventTitle(r.What)
		}
		key := fmt.Sprintf("reminder:%d:%t:%s:%d", r.JobID, r.Event, r.What, r.At.Unix())
		tag, err := pool.Exec(ctx, `
			INSERT INTO notifications (user_id, kind, key, job_id, title, body, at, created_at)
			VALUES ($1, 'reminder', $2, $3, $4, $5, $6, $7)
			ON CONFLICT (user_id, key) DO NOTHING`,
			r.UserID, key, r.JobID, title, r.Title+" at "+r.Company, r.At, now)
		if err != nil {
			return total, fmt.Errorf("reminder notice: %w", err)
		}
		total += int(tag.RowsAffected())
	}
	return total, nil
}

func eventTitle(kind string) string {
	switch kind {
	case "phone_screen":
		return "Phone screen"
	case "interview":
		return "Interview"
	case "onsite":
		return "Onsite"
	case "assessment":
		return "Assessment due"
	case "offer_call":
		return "Offer call"
	}
	return "Event"
}
