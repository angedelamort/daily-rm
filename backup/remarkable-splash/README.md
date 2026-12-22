# Stock reMarkable splash images

Downloaded from this tablet (`reMarkable 1.0`, firmware 3.30.0.119) on 2026-12-22.

All files are 1404×1872 PNG.

A second copy lives on the device at `/home/root/splash-backup/`.

Restore the stock sleep screen after a custom dashboard:

```sh
# If xochitl.conf has SleepScreenPath, remove that line and restart xochitl.
# If /usr/share/remarkable/suspended.png was replaced:
scp backup/remarkable-splash/suspended.png root@10.11.99.1:/usr/share/remarkable/suspended.png
ssh root@10.11.99.1 "systemctl restart xochitl"
```
