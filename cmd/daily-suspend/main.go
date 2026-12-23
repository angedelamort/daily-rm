package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"news-reader/dailyrm/update"
	"news-reader/dailysuspend"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: daily-suspend pair <code> | fetch | install | uninstall | status | sleep-hook pre|post\n")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "pair":
		if len(os.Args) < 3 {
			log.Fatal("pair needs a 6-digit code")
		}
		if err := pair(os.Args[2]); err != nil {
			log.Fatal(err)
		}
	case "fetch":
		if err := fetch(); err != nil {
			log.Fatal(err)
		}
	case "install":
		if err := dailysuspend.Install(); err != nil {
			log.Fatal(err)
		}
		fmt.Println("suspend screen installed")
	case "uninstall":
		if err := dailysuspend.Uninstall(); err != nil {
			log.Fatal(err)
		}
		fmt.Println("suspend screen removed")
	case "status":
		if dailysuspend.Installed() {
			fmt.Println("installed")
		} else {
			fmt.Println("not installed")
		}
	case "sleep-hook":
		phase := "post"
		if len(os.Args) > 2 {
			phase = os.Args[2]
		}
		if err := dailysuspend.Hook(phase); err != nil {
			log.Printf("sleep-hook: %v", err)
		}
		return
	default:
		log.Fatalf("unknown command %s", os.Args[1])
	}
}

func pair(code string) error {
	cfg, err := dailysuspend.Load()
	if err != nil {
		cfg = &dailysuspend.Config{Timezone: "America/Toronto", Slots: "06:00,12:00,17:00"}
	}
	if cfg.ServerURL == "" {
		return fmt.Errorf("set server_url in %s first", dailysuspend.ConfigPath())
	}
	body, _ := json.Marshal(map[string]string{
		"code": code, "name": "reMarkable 1", "model": "reMarkable 1.0", "agent_version": update.Version,
	})
	resp, err := http.Post(strings.TrimRight(cfg.ServerURL, "/")+"/api/device/pair", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var out struct {
		DeviceID string `json:"device_id"`
		Token    string `json:"token"`
		Error    string `json:"error"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if resp.StatusCode != http.StatusOK {
		if out.Error == "" {
			out.Error = resp.Status
		}
		return fmt.Errorf("%s", out.Error)
	}
	cfg.DeviceID = out.DeviceID
	cfg.Token = out.Token
	if err := dailysuspend.Save(cfg); err != nil {
		return err
	}
	fmt.Println("paired", out.DeviceID)
	return nil
}

func fetch() error {
	cfg, err := dailysuspend.Load()
	if err != nil {
		return err
	}
	start := time.Now()
	hash, unchanged, err := dailysuspend.Fetch(cfg)
	result := "success"
	stage := "download"
	msg := ""
	if err != nil {
		result = "failed"
		msg = err.Error()
	} else if unchanged {
		result = "unchanged"
	}
	_ = dailysuspend.Report(cfg, map[string]any{
		"at": time.Now().UTC(), "slot": "manual", "result": result, "stage": stage,
		"error": msg, "image_hash": hash, "duration_ms": time.Since(start).Milliseconds(),
		"agent_version": update.Version, "wifi": "up",
	})
	if err != nil {
		return err
	}
	fmt.Println("wrote", dailysuspend.ImagePath())
	return nil
}
