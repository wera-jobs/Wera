package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PushSubscription is one of a user's devices that gets their notices.
type PushSubscription struct {
	ID       int64  `json:"id"`
	UserID   int64  `json:"-"`
	Endpoint string `json:"endpoint"`
	P256dh   string `json:"-"`
	Auth     string `json:"-"`
	Device   string `json:"device"`
}

// SavePushSubscription saves (or moves to this user) a device's subscription.
func SavePushSubscription(ctx context.Context, pool *pgxpool.Pool, userID int64, s PushSubscription) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, device) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (endpoint) DO UPDATE SET user_id = $1, p256dh = $3, auth = $4, device = $5, failures = 0`,
		userID, s.Endpoint, s.P256dh, s.Auth, s.Device)
	return err
}

// DeletePushSubscription removes one of the user's devices.
func DeletePushSubscription(ctx context.Context, pool *pgxpool.Pool, userID int64, endpoint string) error {
	_, err := pool.Exec(ctx, `DELETE FROM push_subscriptions WHERE user_id = $1 AND endpoint = $2`, userID, endpoint)
	return err
}

// UserPushSubscriptions lists the user's devices.
func UserPushSubscriptions(ctx context.Context, pool *pgxpool.Pool, userID int64) ([]PushSubscription, error) {
	return pushSubscriptions(ctx, pool, `WHERE user_id = $1`, userID)
}

func pushSubscriptions(ctx context.Context, pool *pgxpool.Pool, where string, args ...any) ([]PushSubscription, error) {
	rows, err := pool.Query(ctx, `SELECT id, user_id, endpoint, p256dh, auth, device FROM push_subscriptions `+where+` ORDER BY id`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (PushSubscription, error) {
		var s PushSubscription
		err := r.Scan(&s.ID, &s.UserID, &s.Endpoint, &s.P256dh, &s.Auth, &s.Device)
		return s, err
	})
}

// PushNotice is a notice due to go to a user's devices.
type PushNotice struct {
	ID     int64
	UserID int64
	Kind   string
	JobID  *int64
	Title  string
	Body   string
	Subs   []PushSubscription
}

// NoticesToPush returns unread notices not sent yet, made since since, for
// users with a device, oldest first, with those devices.
func NoticesToPush(ctx context.Context, pool *pgxpool.Pool, since time.Time, limit int) ([]PushNotice, error) {
	rows, err := pool.Query(ctx, `
		SELECT n.id, n.user_id, n.kind, n.job_id, n.title, n.body FROM notifications n
		WHERE n.pushed_at IS NULL AND n.read_at IS NULL AND n.created_at >= $1
		  AND EXISTS (SELECT 1 FROM push_subscriptions s WHERE s.user_id = n.user_id)
		ORDER BY n.created_at, n.id LIMIT $2`, since, limit)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (PushNotice, error) {
		var n PushNotice
		err := r.Scan(&n.ID, &n.UserID, &n.Kind, &n.JobID, &n.Title, &n.Body)
		return n, err
	})
	if err != nil || len(out) == 0 {
		return out, err
	}
	users := make([]int64, 0, len(out))
	for _, n := range out {
		users = append(users, n.UserID)
	}
	subs, err := pushSubscriptions(ctx, pool, `WHERE user_id = ANY($1)`, users)
	if err != nil {
		return nil, err
	}
	byUser := map[int64][]PushSubscription{}
	for _, s := range subs {
		byUser[s.UserID] = append(byUser[s.UserID], s)
	}
	for i := range out {
		out[i].Subs = byUser[out[i].UserID]
	}
	return out, nil
}

// MarkPushed records that the notices went out (or were given up on).
func MarkPushed(ctx context.Context, pool *pgxpool.Pool, ids []int64) error {
	_, err := pool.Exec(ctx, `UPDATE notifications SET pushed_at = now() WHERE id = ANY($1)`, ids)
	return err
}

// PushResult records how a send to a device went: ok, gone (the browser
// dropped it: removed) or failed (counted; removed after many in a row).
func PushResult(ctx context.Context, pool *pgxpool.Pool, id int64, ok, gone bool) error {
	var err error
	switch {
	case gone:
		_, err = pool.Exec(ctx, `DELETE FROM push_subscriptions WHERE id = $1`, id)
	case ok:
		_, err = pool.Exec(ctx, `UPDATE push_subscriptions SET failures = 0, last_ok_at = now() WHERE id = $1`, id)
	default:
		_, err = pool.Exec(ctx, `UPDATE push_subscriptions SET failures = failures + 1 WHERE id = $1`, id)
		if err == nil {
			_, err = pool.Exec(ctx, `DELETE FROM push_subscriptions WHERE id = $1 AND failures >= $2`, id, maxPushFailures)
		}
	}
	return err
}

// maxPushFailures is how many failed sends in a row drop a device.
const maxPushFailures = 20
