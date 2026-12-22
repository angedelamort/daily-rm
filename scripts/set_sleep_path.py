"""Put SleepScreenPath under [General] without printing xochitl.conf."""
from __future__ import annotations

from pathlib import Path

import paramiko

ROOT = Path(__file__).resolve().parents[1]
KEY = "SleepScreenPath=/home/root/.local/share/daily-reader/suspended.png\n"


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
    path = "/home/root/.config/remarkable/xochitl.conf"
    with sftp.file(path, "r") as f:
        text = f.read().decode("utf-8", "replace")
    lines = [ln for ln in text.splitlines(True) if not ln.startswith("SleepScreenPath=")]
    out: list[str] = []
    inserted = False
    for ln in lines:
        out.append(ln)
        if not inserted and ln.strip() == "[General]":
            out.append(KEY)
            inserted = True
    if not inserted:
        out.insert(0, "[General]\n" + KEY)
    with sftp.file(path, "w") as f:
        f.write("".join(out))
    sftp.close()
    client.close()
    print("SleepScreenPath set under [General]")


if __name__ == "__main__":
    main()
