package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"news-reader/dailyrm/api"
	"news-reader/dailyrm/cache"
	"news-reader/dailyrm/config"
	"news-reader/dailyrm/fb"
	"news-reader/dailyrm/input"
	"news-reader/dailyrm/ui"
	"news-reader/dailyrm/update"
)

func main() {
	cfgPath := flag.String("config", "", "path to config.json")
	fbPath := flag.String("fb", "/dev/fb0", "framebuffer device")
	noXochitl := flag.Bool("no-xochitl", false, "do not stop/start xochitl")
	flag.Parse()
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err := run(ctx, *cfgPath, *fbPath, *noXochitl)
	var restart *update.RestartRequired
	if errors.As(err, &restart) {
		log.Printf("restarting after update")
		err = update.Restart(restart.Path)
	}
	if err != nil && err != context.Canceled {
		log.Fatal(err)
	}
}

func run(ctx context.Context, cfgPath, fbPath string, noXochitl bool) error {
	if !noXochitl {
		defer func() {
			_ = exec.Command("systemctl", "reset-failed", "xochitl.service").Run()
			_ = exec.Command("systemctl", "start", "xochitl.service").Run()
		}()
		if err := exec.Command("systemctl", "stop", "xochitl.service").Run(); err != nil {
			log.Printf("stop xochitl: %v (continuing)", err)
		}
		time.Sleep(400 * time.Millisecond)
	}
	device, err := fb.Open(fbPath)
	if err != nil {
		return fmt.Errorf("framebuffer: %w", err)
	}
	defer device.Close()

	cfg, resolved, err := config.LoadOrCreate(cfgPath)
	if err != nil {
		return err
	}
	client := api.New(cfg.ServerURL, cfg.Token)
	store, err := cache.New(config.CacheDir())
	if err != nil {
		return err
	}
	w, h := device.Size()
	inDev, err := input.Open(w, h)
	if err != nil {
		return err
	}
	defer inDev.Close()
	return ui.New(cfg, resolved, client, store, device, inDev).Run(ctx)
}
