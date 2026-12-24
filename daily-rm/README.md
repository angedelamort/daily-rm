# daily-rm

Native reMarkable 1 client for Daily Reader. The tablet displays server-rendered 1404×1872 screens.

## Screenshots

| Suspend dashboard | Homepage |
| :---: | :---: |
| ![Suspend dashboard](../docs/screenshots/suspend.png) | ![Daily Reader homepage](../docs/screenshots/home.png) |

| Weather | Sports |
| :---: | :---: |
| ![Weather](../docs/screenshots/weather.png) | ![Sports](../docs/screenshots/sports.png) |

## Install (USB SSH)

Password: Settings → Help → Copyrights and licenses. USB address `10.11.99.1`.

Do **not** install on `/` — the rootfs is nearly full. Keep the binaries under `/home/root/apps`.

### 1. Get the tablet binaries

Download these three files from the [latest GitHub release](https://github.com/angedelamort/daily-rm/releases/latest) and save them in `dist/`:

- [daily-rm-linux-armv7](https://github.com/angedelamort/daily-rm/releases/latest/download/daily-rm-linux-armv7)
- [daily-suspend-linux-armv7](https://github.com/angedelamort/daily-rm/releases/latest/download/daily-suspend-linux-armv7)
- [daily-rm-launcher-linux-armv7](https://github.com/angedelamort/daily-rm/releases/latest/download/daily-rm-launcher-linux-armv7)

To build from source instead, from the repo root:

```powershell
$env:GOOS="linux"; $env:GOARCH="arm"; $env:GOARM="7"; $env:CGO_ENABLED="0"
go build -ldflags="-s -w" -o dist/daily-rm-linux-armv7 ./cmd/daily-rm
go build -ldflags="-s -w" -o dist/daily-suspend-linux-armv7 ./cmd/daily-suspend
go build -ldflags="-s -w" -o dist/daily-rm-launcher-linux-armv7 ./cmd/daily-rm-launcher
```

### 2. Copy the binaries

```powershell
ssh root@10.11.99.1 "mkdir -p /home/root/apps /home/root/.config/daily-reader /home/root/.cache/daily-rm /home/root/.local/share/daily-reader"
scp dist/daily-rm-linux-armv7 root@10.11.99.1:/home/root/apps/daily-rm
scp dist/daily-suspend-linux-armv7 root@10.11.99.1:/home/root/apps/daily-suspend
scp dist/daily-rm-launcher-linux-armv7 root@10.11.99.1:/home/root/apps/daily-rm-launcher
ssh root@10.11.99.1 "chmod +x /home/root/apps/daily-rm /home/root/apps/daily-suspend /home/root/apps/daily-rm-launcher"
```

### 3. Pair the tablet

In the web UI, open **Devices → Register tablet** and note the 6-digit code.

On the tablet, create `/home/root/.config/daily-reader/config.json`:

```json
{
  "server_url": "http://10.11.99.2:8099",
  "font_size": "medium",
  "full_refresh_every": 6
}
```

Windows Firewall on this PC currently blocks inbound `:8099`, so keep `python scripts/usb_tunnel.py` running and use `http://127.0.0.1:8099` as the tablet server URL. Then pair:

```sh
/home/root/apps/daily-suspend pair 123456
```

Pairing writes the device token. Copy `server_url`, `device_id` and `token` into `config.json` as well, or pair from Daily Reader Settings.

### 4. Install the launcher

The launcher adds the **Daily Reader** book to My Files and starts the service that opens the app when that book is tapped:

```sh
/home/root/apps/daily-rm-launcher install
```

If the book is still missing after Daily Reader is running, open **Settings** and tap **Add Daily Reader book**. That downloads the launcher from GitHub when needed, then installs it.

### 5. Open Daily Reader

Open the **Daily Reader** book in My Files, same idea as Yomi Reader. Long-press Home still launches Yomi from the stock interface. Exit returns to My Files so the book can be opened again.

First launch over SSH (stops `xochitl`, restores it on exit):

```sh
/home/root/apps/daily-rm
```

If the server is down or the address is wrong, Daily Reader opens a recovery screen instead of hanging. Change the server URL there, then tap **Save & connect**, or tap **Exit Daily Reader**.

Power button returns to the stock interface. Hold the Home button for 3 seconds and release to exit Daily Reader the same way; Yomi stays closed because Daily Reader keeps the stock interface stopped until that hold is finished. Physical left/right turn homepage or article pages. A short Home press goes back. Settings also has **Exit Daily Reader**. On the homepage, **Début** returns to the first page and **Actualiser** asks the server for fresh news. Saved screens expire after 30 minutes; **Refresh saved screens** drops them immediately.

After the first USB install, later Daily Reader upgrades are done from the tablet. Open **Settings**, tap **Check for update**, then **Install & restart** when a newer GitHub release is available. That replaces the reader, suspend agent, and launcher binaries. The tablet needs internet access to GitHub.

## Suspend image

After pairing, open Daily Reader **Settings**. If the sleep hook is missing, tap **Install suspend screen**. That downloads `daily-suspend` when needed, installs the wake hook, points xochitl at the dashboard, and fetches the current image.

If `/home/root/apps/daily-rm-launcher` is already on the tablet, that same tap also installs the launcher and the **Daily Reader** book. Copy the launcher in step 2 so a first install can finish from Settings.

To pull a new dashboard immediately, tap **Refresh suspend screen**. The tablet downloads the current image and shows it, without waiting for the next 06:00 / 12:00 / 17:00 sync.

To undo it, tap **Remove suspend screen**. Stock splash backups stay in `backup/remarkable-splash/` and `/home/root/splash-backup/`.

Manual install over SSH:

```sh
/home/root/apps/daily-suspend install
/home/root/apps/daily-rm-launcher install
```

The reMarkable firmware has no Python, so the hook is a tiny shell wrapper at `/lib/systemd/system-sleep/daily-reader`.
