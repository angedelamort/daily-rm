# Daily Reader

Self-hosted news and weather for a reMarkable 1. The Go server (`news-reader`) polls feeds, fetches weather/calendar/scores, and renders 1404×1872 e-ink screens. The tablet apps are `daily-rm` (interactive reader) and `daily-suspend` (sleep dashboard agent).

GitHub: [angedelamort/daily-rm](https://github.com/angedelamort/daily-rm)

## Screenshots

| Suspend dashboard | Homepage |
| :---: | :---: |
| ![Suspend dashboard](docs/screenshots/suspend.png) | ![Daily Reader homepage](docs/screenshots/home.png) |

| Weather | Sports |
| :---: | :---: |
| ![Weather](docs/screenshots/weather.png) | ![Sports](docs/screenshots/sports.png) |

## Quick start

```powershell
go run .
# http://localhost:8099
# first login: admin / admin
```

Add your feeds on the **Feeds** page, then open **Preview** to see the suspend dashboard and Daily Reader homepage at tablet resolution.

Login: `admin` / `admin` on an empty database. Windows Firewall may block the tablet from reaching `:8099`; `python scripts/usb_tunnel.py` forwards the reMarkable USB link to the local server.

```powershell
# Tablet binaries
$env:GOOS="linux"; $env:GOARCH="arm"; $env:GOARM="7"; $env:CGO_ENABLED="0"
go build -ldflags="-s -w" -o dist/daily-rm-linux-armv7 ./cmd/daily-rm
go build -ldflags="-s -w" -o dist/daily-suspend-linux-armv7 ./cmd/daily-suspend
go build -ldflags="-s -w" -o dist/daily-rm-launcher-linux-armv7 ./cmd/daily-rm-launcher
```

First tablet install, including the My Files launcher: [daily-rm/README.md](daily-rm/README.md). Implementation plan: [PLAN.md](PLAN.md).

## Releases

Tag `v*` to publish GHCR images, Synology tarballs, `daily-rm-linux-armv7`, `daily-suspend-linux-armv7`, and `daily-rm-launcher-linux-armv7`, same pattern as yomi-reader. The tablet **Check for update** flow downloads those GitHub assets, so later Daily Reader upgrades do not need USB.

### Updating the server

The tablet checks the app only. The server draws the home screen, including the pager buttons, and removes duplicate stories. Check its version at `http://<server>:8099/healthz`.

- **Registry**: Set the Compose service image to `ghcr.io/angedelamort/news-reader:0.1.6` (replace `0.1.6` with the desired release without the leading v). Run `docker compose up -d --pull always --no-build news-reader`.
- **Offline Synology**: Import the matching `news-reader-v0.1.6.tar.gz` from GitHub Releases and recreate the container with the existing data volume and settings.

Verify `/healthz` and refresh the tablet home screen.

## Configuration

See `.env.example`. Defaults: port `8099`, timezone `America/Toronto`, weather Montréal.
