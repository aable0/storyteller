package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// PushSubscription is one browser that gets push notifications for its
// user (a row of push_subscriptions). Endpoint, P256dh and Auth come
// from the browser's PushSubscription; Locale is the app's language
// there, for the notification's wording.
type PushSubscription struct {
	UserID   int64
	Endpoint string
	P256dh   string
	Auth     string
	Locale   string
}

// SavePushSubscription stores a browser's subscription for the user. The
// same endpoint again (the page re-sends it on every load) updates the
// keys and language, and moves it to this user if someone else had it:
// a browser shows one account's notifications, the one logged in there.
func SavePushSubscription(ctx context.Context, sub PushSubscription) error {
	_, err := DB.Exec(ctx, `
		INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, locale)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (endpoint) DO UPDATE
		SET user_id = EXCLUDED.user_id, p256dh = EXCLUDED.p256dh, auth = EXCLUDED.auth,
		    locale = EXCLUDED.locale, updated_at = now()`,
		sub.UserID, sub.Endpoint, sub.P256dh, sub.Auth, sub.Locale)
	if err != nil {
		return fmt.Errorf("save push subscription: %w", err)
	}
	return nil
}

// DeletePushSubscription removes the user's subscription with this
// endpoint. Someone else's, or one that's already gone, is left alone
// without an error, so turning notifications off can be repeated.
func DeletePushSubscription(ctx context.Context, userID int64, endpoint string) error {
	_, err := DB.Exec(ctx,
		`DELETE FROM push_subscriptions WHERE user_id = $1 AND endpoint = $2`, userID, endpoint)
	if err != nil {
		return fmt.Errorf("delete push subscription: %w", err)
	}
	return nil
}

// DeleteGonePushSubscription removes a subscription whose push service
// answered that it no longer exists (the browser unsubscribed, or the
// app was uninstalled).
func DeleteGonePushSubscription(ctx context.Context, endpoint string) error {
	_, err := DB.Exec(ctx, `DELETE FROM push_subscriptions WHERE endpoint = $1`, endpoint)
	if err != nil {
		return fmt.Errorf("delete gone push subscription: %w", err)
	}
	return nil
}

// PushSubscriptionsFor returns every subscription of the given users.
func PushSubscriptionsFor(ctx context.Context, userIDs []int64) ([]PushSubscription, error) {
	rows, err := DB.Query(ctx, `
		SELECT user_id, endpoint, p256dh, auth, locale
		FROM push_subscriptions WHERE user_id = ANY($1) ORDER BY id`, userIDs)
	if err != nil {
		return nil, fmt.Errorf("select push subscriptions: %w", err)
	}
	subs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (PushSubscription, error) {
		var s PushSubscription
		err := row.Scan(&s.UserID, &s.Endpoint, &s.P256dh, &s.Auth, &s.Locale)
		return s, err
	})
	if err != nil {
		return nil, fmt.Errorf("read push subscriptions: %w", err)
	}
	return subs, nil
}
