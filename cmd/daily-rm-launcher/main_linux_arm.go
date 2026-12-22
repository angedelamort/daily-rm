//go:build linux && arm

// Command daily-rm-launcher opens Daily Reader when its My Files shortcut is opened.
package main

import (
	"context"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"news-reader/dailyrm/launcher"
)

const service = "daily-rm.service"

func main() {
	if len(os.Args) == 2 && os.Args[1] == "return-home" {
		if err := launcher.ClearLauncherDocument(); err != nil {
			log.Printf("return to My Files: %v", err)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "install" {
		if err := launcher.Install(); err != nil {
			log.Fatal(err)
		}
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	notebook, err := launcher.LoadNotebook()
	if err != nil {
		log.Printf("library launcher disabled: %v", err)
	}
	if notebook != nil {
		log.Print("Daily Reader library launcher ready")
	} else {
		log.Print("Daily Reader library launcher waiting for the shortcut book")
	}
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if notebook == nil {
				notebook, _ = launcher.LoadNotebook()
				continue
			}
			if notebook.Opened(ctx) {
				startReader(ctx)
			}
		}
	}
}

func startReader(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	state, err := launcher.ActiveState(ctx, service)
	if err != nil {
		log.Printf("check reader service: %v", err)
		return
	}
	switch state {
	case "active", "activating":
		return
	case "inactive", "failed":
	default:
		return
	}
	if exec.CommandContext(ctx, "pgrep", "-x", "daily-rm").Run() == nil {
		log.Print("Daily Reader is already running outside the launcher service")
		return
	}
	if exec.CommandContext(ctx, "pgrep", "-x", "yomi-rm").Run() == nil {
		log.Print("Yomi is running; not opening Daily Reader")
		return
	}
	if stockState, err := launcher.ActiveState(ctx, "xochitl.service"); err != nil || stockState != "active" {
		return
	}
	if output, err := exec.CommandContext(ctx, "systemctl", "start", service).CombinedOutput(); err != nil {
		log.Printf("start reader: %v: %s", err, output)
	}
}
