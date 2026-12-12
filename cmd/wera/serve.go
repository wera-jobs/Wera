// Command dispatch for `wera serve`: the REST API + metrics.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"wera/internal/alerts"
	"wera/internal/api"
	"wera/internal/config"
	"wera/internal/debugrun"
	"wera/internal/logx"
	"wera/internal/metrics"
	"wera/internal/notify"
	"wera/internal/pipeline"
	"wera/internal/resume"
	"wera/internal/store"
)

// runServe implements `wera serve`: REST API on HTTP_ADDR (localhost by
// default per PLAN.md section 9) with graceful shutdown on SIGINT/SIGTERM.
func runServe(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}

	env, err := config.LoadEnv()
	if err != nil {
		return err
	}
	log := logx.CanceledIsInfo(config.NewLogger(env))

	// Graceful shutdown on SIGINT/SIGTERM: everything started below
	// (FillPay, the outbox, session cleanup, matching) stops with ctx.
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	// One pool for the API and the pipeline it runs (matching after a
	// profile save, scoring added jobs), closed on the way out.
	p, err := buildPipeline(ctx)
	if err != nil {
		return err
	}
	pool := p.Pool
	defer pool.Close()
	reg := metrics.New()
	p.Metrics = reg

	inds, err := config.LoadIndustries(config.DefaultIndustriesPath)
	if err != nil {
		return err
	}
	roles, err := config.LoadRoles(config.DefaultRolesPath)
	if err != nil {
		return err
	}
	// After a profile save, match that user's jobs right away instead of
	// waiting for the next scheduled run. At most MATCH_CONCURRENCY run at
	// once: a burst of sign-ups queues here instead of each starting its own
	// AI calls and queue-sized queries in the API process.
	matchSlots := make(chan struct{}, max(1, env.MatchConcurrency))
	matchUser := func(ctx context.Context, userID int64) {
		ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
		defer cancel()
		select {
		case matchSlots <- struct{}{}:
			defer func() { <-matchSlots }()
		case <-ctx.Done():
			log.Error("matching after profile save timed out waiting for a slot", "user_id", userID)
			return
		}
		prof, err := store.GetProfile(ctx, pool, userID)
		if err != nil || prof == nil || !prof.Ready() {
			return
		}
		// MatchUser skips a user whose lock is taken: wait out a setup
		// prefilter still running instead of leaving the user unscored.
		release, err := store.WaitUserLock(ctx, pool, userID)
		if err != nil {
			log.Error("matching after profile save failed", "user_id", userID, "err", err)
			return
		}
		release(ctx)
		ex, st, err := p.MatchUser(ctx, prof)
		if err != nil {
			log.Error("matching after profile save failed", "user_id", userID, "err", err)
			return
		}
		scored := 0
		if st != nil {
			scored = st.Scored + st.Reused
		}
		log.Info("matched after profile save", "user_id", userID, "excluded", ex, "scored", scored)
	}
	// "Run now" from the dashboard. If it deferred companies for job board
	// maintenance, one catch-up run follows when the window ends (the
	// advisory lock keeps it from overlapping a worker run).
	runNow := func(ctx context.Context) (bool, error) {
		ran, err := p.RunOnce(ctx)
		if at := p.CatchUpAt; ran && !at.IsZero() {
			log.Info("catch-up run after job board maintenance", "at", at.Add(2*time.Minute).Format(time.RFC3339))
			go func() { //nolint:gosec // a one-off catch-up run after the maintenance window
				time.Sleep(time.Until(at) + 2*time.Minute)
				if _, err := p.RunOnce(context.Background()); err != nil {
					log.Error("catch-up run failed", "err", err)
				}
			}()
		}
		return ran, err
	}
	// Jobs saved before pay was read get it now, without waiting for the next run.
	go pipeline.FillPay(ctx, pool, log)
	boards := pipeline.NewSourceRegistry(env)
	adminCfg := config.LoadAdmin()
	srv := &api.Server{
		Pool:        pool,
		Log:         log,
		Metrics:     reg,
		Industries:  inds.Industries,
		RunPipeline: runNow,
		Roles:       roles,
		Env:         env,
		Admin:       &adminCfg,
		MatchUser:   matchUser,
		PrepareUser: func(ctx context.Context, userID int64) error {
			t0 := time.Now()
			prof, err := store.GetProfile(ctx, pool, userID)
			if err != nil || prof == nil || !prof.Ready() {
				return err
			}
			// A setup prefilter may still hold the lock; most of its work
			// is then done.
			release, err := store.WaitUserLock(ctx, pool, userID)
			if err != nil {
				return err
			}
			lockMS := time.Since(t0).Milliseconds()
			t1 := time.Now()
			_, err = pipeline.FilterUserWithoutRanking(ctx, pool, p.Engine, prof, reg)
			filterMS := time.Since(t1).Milliseconds()
			release(context.Background())
			log.Info("prepare user filtered", "user_id", userID, "lock_ms", lockMS, "filter_ms", filterMS, "err", err)
			if err != nil {
				return err
			}
			// Rank pending matches in the background so first profile save never waits 45s (#390).
			go func(pr *store.Profile) {
				rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 60*time.Second)
				defer cancel()
				rt := time.Now()
				if _, rerr := pipeline.RankPending(rctx, pool, pipeline.NewEmbedder(env, log), pr); rerr != nil {
					log.Warn("background rank pending failed", "user_id", pr.UserID, "ms", time.Since(rt).Milliseconds(), "err", rerr)
				} else {
					log.Info("background rank pending finished", "user_id", pr.UserID, "ms", time.Since(rt).Milliseconds())
				}
			}(prof)
			return nil
		},
		Prefilter: func(ctx context.Context, userID int64) error {
			return pipeline.Prefilter(ctx, pool, p.Engine, userID)
		},
		ScoreNow: p.ScoreNow,
		ShareJob: func(ctx context.Context, jobID, addedBy int64) {
			offered, suited, err := p.ShareJob(ctx, jobID, addedBy)
			if err != nil {
				log.Error("sharing an added job failed", "job_id", jobID, "err", err)
				return
			}
			log.Info("shared an added job", "job_id", jobID, "offered", offered, "suited", suited)
		},
		FindBoard: func(ctx context.Context, company, title string, hints []string) (string, string, int, bool) {
			b, ok := pipeline.FindBoard(ctx, boards, company, title, hints)
			return b.ATS, b.Token, b.Jobs, ok
		},
		CheckBoard: func(ctx context.Context, ats, token string) (int, error) {
			return pipeline.CheckBoard(ctx, boards, ats, token)
		},
		Resumes: resume.NewRenderer(env.TypstBin),

		SignupEnabled:  env.SignupEnabled,
		SignupsPerHour: env.SignupsPerHour,
		UserBudgetUSD:  env.UserBudgetUSD,
		CookieSecure:   env.CookieSecure,
		PublicOrigins:  env.PublicOrigins,
		TrustProxy:     env.TrustProxy,
	}

	// The debugging practice's sandbox, when one is set up (docker-compose wera-runner).
	if sock := os.Getenv("RUNNER_SOCKET"); sock != "" {
		srv.Runner = debugrun.NewClient(sock)
	}

	// Email is off until MAIL_PROVIDER is set; then queued mail goes out
	// from this process every few seconds.
	if srv.Notify, err = notify.New(pool, env.Mail, log); err != nil {
		return fmt.Errorf("email: %w", err)
	}
	if srv.Notify.Enabled() {
		log.Info("email enabled", "provider", env.Mail.Provider, "from", env.Mail.From)
	}

	// Admin alerts (wera-admin#82, #87): the instance that serves the
	// console watches the service and sends problems to the admins' phones.
	if srv.Alerts, err = alerts.SenderFromEnv(pool, log); err != nil {
		return fmt.Errorf("alerts: %w", err)
	}
	if adminCfg.Routes {
		publicHealth := os.Getenv("ALERT_PUBLIC_HEALTH_URL")
		if publicHealth == "" && env.Mail.PublicURL != "" {
			publicHealth = env.Mail.PublicURL + "/healthz"
		}
		checker := &alerts.Checker{Pool: pool, Log: log, HTTP: &http.Client{Timeout: 15 * time.Second}, Cfg: alerts.Config{
			MonthlyCapUSD: env.MaxMonthlyCostUSD,
			EmailOn:       srv.Notify.Enabled(),
			EmbedURL:      env.EmbedBaseURL,
			PublicHealth:  publicHealth,
			TypstOK:       srv.Resumes.Available,
			NextRun: func(after time.Time) time.Time {
				if env.RunSchedule != nil {
					return env.RunSchedule.Next(after)
				}
				return after.Add(env.RunInterval)
			},
		}}
		go alerts.Watch(ctx, checker, srv.Alerts, env.RunZone)
		log.Info("admin alerts on", "channels", srv.Alerts.Channels())
	}

	httpServer := &http.Server{
		Addr:              env.HTTPAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		// Slow clients cannot hold connections open forever. Reads cover a
		// resume upload on a slow link; writes cover the slowest handler
		// (a profile save that filters and ranks ~40k jobs, or an LLM call).
		ReadTimeout:    60 * time.Second,
		WriteTimeout:   120 * time.Second,
		IdleTimeout:    120 * time.Second,
		MaxHeaderBytes: 64 << 10,
	}

	if srv.Notify.Enabled() {
		go srv.Notify.Run(ctx, 5*time.Second)
	}
	serverErr := make(chan error, 1)
	go func() { serverErr <- httpServer.ListenAndServe() }()

	// Expired sessions are useless; sweep them hourly.
	go func() {
		for {
			if n, err := store.DeleteExpiredSessions(ctx, pool); err != nil {
				log.Warn("session cleanup failed", "err", err)
			} else if n > 0 {
				log.Info("expired sessions removed", "sessions", n)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Hour):
			}
		}
	}()

	log.Info("api listening", "addr", env.HTTPAddr)
	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		log.Info("shutdown signal received; draining")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return httpServer.Shutdown(shutdownCtx)
	}
}
