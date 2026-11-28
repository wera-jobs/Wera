package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"wera/internal/config"
	"wera/internal/store"
)

const liveTestUsage = `usage: wera live-test import [FILE]

Records a night of the extension's live test (wera-extension
scripts/live-test.mjs), read from FILE or standard input:
{"ran_on": "2026-11-28", "systems": [{"system", "postings", "failed",
"fields", "filled", "required", "required_filled"}]}. The admin app shows
the results under Autofill quality`

func runLiveTest(ctx context.Context, args []string) error {
	if len(args) < 1 || args[0] != "import" {
		return errors.New(liveTestUsage)
	}
	var in io.Reader = os.Stdin
	if len(args) > 1 && args[1] != "-" {
		f, err := os.Open(args[1]) //nolint:gosec // an admin CLI argument naming a local file
		if err != nil {
			return err
		}
		defer f.Close()
		in = f
	}
	var night struct {
		RanOn   string                 `json:"ran_on"`
		Systems []store.LiveTestResult `json:"systems"`
	}
	if err := json.NewDecoder(in).Decode(&night); err != nil {
		return fmt.Errorf("read results: %w", err)
	}
	day, err := time.Parse("2006-01-02", night.RanOn)
	if err != nil {
		return fmt.Errorf("ran_on: %w", err)
	}
	if len(night.Systems) == 0 || len(night.Systems) > 100 {
		return errors.New("results: no systems, or too many")
	}
	env, err := config.LoadEnv()
	if err != nil {
		return err
	}
	pool, err := store.Open(ctx, env.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := store.SaveLiveTest(ctx, pool, day, night.Systems); err != nil {
		return err
	}
	fmt.Printf("recorded %d systems for %s\n", len(night.Systems), night.RanOn)
	return nil
}
