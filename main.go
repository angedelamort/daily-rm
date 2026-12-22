package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"news-reader/api"
	"news-reader/app"
	"news-reader/auth"
	"news-reader/config"
	"news-reader/extract"
	"news-reader/feeds"
	"news-reader/store"
)

var version = "dev"

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	db, err := store.Open(cfg.DataPath)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()
	st := store.New(db)
	if err := st.Seed(); err != nil {
		log.Fatalf("seed: %v", err)
	}
	core := app.New(cfg, st)
	if err := core.EnsureDirs(); err != nil {
		log.Fatalf("data: %v", err)
	}
	au := auth.New(st)
	if err := au.Bootstrap(cfg.AdminUser, cfg.AdminPass); err != nil {
		log.Fatalf("auth: %v", err)
	}
	poller := feeds.New(st)
	ex := extract.New(st, cfg.DataPath)

	srvAPI := &api.Server{
		App:     core,
		Auth:    au,
		Feeds:   poller,
		Extract: ex,
		Static:  cfg.StaticDir,
		Version: version,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go loop(ctx, core, poller, ex)

	httpSrv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           srvAPI.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	go func() {
		log.Printf("news-reader %s listening on :%s (data=%s)", version, cfg.Port, cfg.DataPath)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdown)
}

func loop(ctx context.Context, core *app.App, poller *feeds.Poller, ex *extract.Service) {
	run := func() {
		if _, err := poller.PollAll(ctx); err != nil {
			log.Printf("poll: %v", err)
		}
		ex.RunPending(ctx, 80)
		if err := core.Sports.Refresh(); err != nil {
			log.Printf("sports: %v", err)
		}
		core.Invalidate()
		_ = core.Store.PurgeOld(core.Cfg.ArticleRetentionDays, core.Cfg.DeviceLogRetentionDays)
	}
	run()
	t := time.NewTicker(20 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			run()
		}
	}
}
