package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"wera/internal/alerts"
)

const alertsUsage = `usage:
  wera alerts vapid-keys >> .env   print a new Web Push key pair as VAPID_PUBLIC_KEY / VAPID_PRIVATE_KEY lines`

// runAlerts implements `wera alerts ...`.
func runAlerts(_ context.Context, args []string) error {
	if len(args) != 1 || args[0] != "vapid-keys" {
		return errors.New(alertsUsage)
	}
	pub, priv, err := alerts.NewVAPIDKeys()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(os.Stdout, "VAPID_PUBLIC_KEY=%s\nVAPID_PRIVATE_KEY=%s\n", pub, priv)
	return err
}
