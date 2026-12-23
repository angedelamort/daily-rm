# daily-rm

Native reMarkable 1 client for Daily Reader. The tablet displays server-rendered 1404×1872 screens.

## Install (USB SSH)

Password: Settings → Help → Copyrights and licenses. USB address `10.11.99.1`.

```powershell
ssh root@10.11.99.1 "mkdir -p /home/root/apps /home/root/.config/daily-reader /home/root/.cache/daily-rm /home/root/.local/share/daily-reader"
scp dist/daily-rm-linux-armv7 root@10.11.99.1:/home/root/apps/daily-rm
scp dist/daily-suspend-linux-armv7 root@10.11.99.1:/home/root/apps/daily-suspend
ssh root@10.11.99.1 "chmod +x /home/root/apps/daily-rm /home/root/apps/daily-suspend"
```

Do **not** install on `/` — the rootfs is nearly full.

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

Launch over SSH (stops `xochitl`, restores it on exit):

```sh
/home/root/apps/daily-rm
```

If the server is down or the address is wrong, Daily Reader opens a recovery screen instead of hanging. Change the server URL there, then tap **Save & connect**, or tap **Exit Daily Reader**.

Power button returns to the stock interface. Hold the Home button for 3 seconds and release to exit Daily Reader the same way; Yomi stays closed because Daily Reader keeps the stock interface stopped until that hold is finished. Physical left/right turn homepage or article pages. A short Home press goes back. Settings also has **Exit Daily Reader**. On the homepage, **Début** returns to the first page and **Actualiser** asks the server for fresh news. **Install & restart** appears only after **Check for update** finds a newer build. Saved screens expire after 30 minutes; **Refresh saved screens** drops them immediately.

Open Daily Reader from My Files with the **Daily Reader** book, same idea as Yomi Reader. Long-press Home still launches Yomi from the stock interface. Exit returns to My Files so the book can be opened again.

In Settings, tap **Add Daily Reader book** if that shortcut is missing. That installs the launcher and creates the book.

## Suspend image

After pairing, open Daily Reader **Settings**. If the sleep hook is missing, tap **Install suspend screen**. That downloads `daily-suspend` when needed, installs the wake hook, points xochitl at the dashboard, and fetches the current image.

To pull a new dashboard immediately, tap **Refresh suspend screen**. The tablet downloads the current image and shows it, without waiting for the next 06:00 / 12:00 / 17:00 sync.

To undo it, tap **Remove suspend screen**. Stock splash backups stay in `backup/remarkable-splash/` and `/home/root/splash-backup/`.

Manual install over SSH:

```sh
/home/root/apps/daily-suspend install
```

The reMarkable firmware has no Python, so the hook is a tiny shell wrapper at `/lib/systemd/system-sleep/daily-reader`.
