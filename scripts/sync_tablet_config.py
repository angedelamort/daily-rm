"""Copy paired suspend.json credentials into the daily-rm reader config."""
from __future__ import annotations

import json
from pathlib import Path

import paramiko

ROOT = Path(__file__).resolve().parents[1]


def load_env() -> dict[str, str]:
    env: dict[str, str] = {}
    for line in (ROOT / ".env").read_text(encoding="utf-8").splitlines():
        line = line.strip()
        if line and not line.startswith("#") and "=" in line:
            k, v = line.split("=", 1)
            env[k.strip()] = v.strip()
    return env


def main() -> None:
    env = load_env()
    client = paramiko.SSHClient()
    client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    client.connect(env.get("remarkable_ip", "10.11.99.1"), username="root", password=env.get("remarkable_pw", ""), timeout=10, allow_agent=False, look_for_keys=False)
    sftp = client.open_sftp()
    with sftp.file("/home/root/.config/daily-reader/suspend.json", "r") as f:
        suspend = json.loads(f.read().decode())
    cfg = {
        "server_url": suspend.get("server_url", "http://127.0.0.1:8099"),
        "device_id": suspend.get("device_id", ""),
        "token": suspend.get("token", ""),
        "font_size": "medium",
        "full_refresh_every": 6,
    }
    with sftp.file("/home/root/.config/daily-reader/config.json", "w") as f:
        f.write(json.dumps(cfg, indent=2) + "\n")
    client.exec_command("chmod 600 /home/root/.config/daily-reader/config.json")
    sftp.close()
    client.close()
    print("reader config synced", "token" if cfg["token"] else "missing-token")


if __name__ == "__main__":
    main()
