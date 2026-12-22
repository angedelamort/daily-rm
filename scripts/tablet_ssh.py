"""USB SSH helper. Reads remarkable_ip / remarkable_pw from .env. Never prints the password."""
from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

import paramiko

ROOT = Path(__file__).resolve().parents[1]


def load_env() -> dict[str, str]:
    env: dict[str, str] = {}
    path = ROOT / ".env"
    if not path.exists():
        raise SystemExit(".env missing")
    for line in path.read_text(encoding="utf-8").splitlines():
        line = line.strip()
        if not line or line.startswith("#") or "=" not in line:
            continue
        k, v = line.split("=", 1)
        env[k.strip()] = v.strip()
    return env


def connect() -> paramiko.SSHClient:
    env = load_env()
    host = env.get("remarkable_ip", "10.11.99.1")
    pw = env.get("remarkable_pw", "")
    client = paramiko.SSHClient()
    client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    client.connect(host, username="root", password=pw, timeout=10, allow_agent=False, look_for_keys=False)
    return client


def run(client: paramiko.SSHClient, cmd: str) -> tuple[int, str, str]:
    stdin, stdout, stderr = client.exec_command(cmd)
    out = stdout.read().decode("utf-8", "replace")
    err = stderr.read().decode("utf-8", "replace")
    return stdout.channel.recv_exit_status(), out, err


def main() -> None:
    p = argparse.ArgumentParser()
    p.add_argument("cmd", nargs="?", default="probe")
    p.add_argument("--server", default="http://10.11.99.2:8099")
    args = p.parse_args()
    client = connect()
    try:
        if args.cmd == "probe":
            code, out, err = run(
                client,
                "uname -a; echo ---; ls -l /home/root/apps; echo ---; "
                f"wget -qO- --timeout=5 {args.server}/healthz; echo; "
                "df -h / /home",
            )
            sys.stdout.write(out)
            sys.stderr.write(err)
            raise SystemExit(code)
        if args.cmd == "install":
            sftp = client.open_sftp()
            run(client, "mkdir -p /home/root/apps /home/root/.config/daily-reader /home/root/.cache/daily-rm /home/root/.local/share/daily-reader")
            sftp.put(str(ROOT / "dist" / "daily-rm-linux-armv7"), "/home/root/apps/daily-rm")
            sftp.put(str(ROOT / "dist" / "daily-suspend-linux-armv7"), "/home/root/apps/daily-suspend")
            run(client, "chmod +x /home/root/apps/daily-rm /home/root/apps/daily-suspend")
            sftp.close()
            print("installed binaries")
            return
        if args.cmd == "push-config":
            cfg = json.loads(sys.stdin.read())
            sftp = client.open_sftp()
            run(client, "mkdir -p /home/root/.config/daily-reader")
            with sftp.file("/home/root/.config/daily-reader/config.json", "w") as f:
                f.write(json.dumps(cfg, indent=2) + "\n")
            with sftp.file("/home/root/.config/daily-reader/suspend.json", "w") as f:
                f.write(json.dumps({
                    "server_url": cfg.get("server_url", ""),
                    "device_id": cfg.get("device_id", ""),
                    "token": cfg.get("token", ""),
                    "timezone": "America/Toronto",
                    "slots": "06:00,12:00,17:00",
                }, indent=2) + "\n")
            run(client, "chmod 600 /home/root/.config/daily-reader/config.json /home/root/.config/daily-reader/suspend.json")
            sftp.close()
            print("wrote tablet config")
            return
        code, out, err = run(client, args.cmd)
        sys.stdout.write(out)
        sys.stderr.write(err)
        raise SystemExit(code)
    finally:
        client.close()


if __name__ == "__main__":
    main()
