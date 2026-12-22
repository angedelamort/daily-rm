"""Forward tablet localhost:8099 to this PC so the reMarkable can reach news-reader over USB SSH."""
from __future__ import annotations

import select
import socket
import threading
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


def pipe(chan: paramiko.Channel, sock: socket.socket) -> None:
    try:
        while True:
            r, _, _ = select.select([chan, sock], [], [], 60)
            if chan in r:
                data = chan.recv(65536)
                if not data:
                    break
                sock.sendall(data)
            if sock in r:
                data = sock.recv(65536)
                if not data:
                    break
                chan.sendall(data)
    finally:
        chan.close()
        sock.close()


def serve_once(env: dict[str, str]) -> None:
    client = paramiko.SSHClient()
    client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    client.connect(
        env.get("remarkable_ip", "10.11.99.1"),
        username="root",
        password=env.get("remarkable_pw", ""),
        timeout=10,
        allow_agent=False,
        look_for_keys=False,
    )
    transport = client.get_transport()
    transport.set_keepalive(15)
    transport.request_port_forward("127.0.0.1", 8099)
    print("USB tunnel ready: tablet http://127.0.0.1:8099 -> PC :8099", flush=True)
    try:
        while True:
            chan = transport.accept(60)
            if chan is None:
                if not transport.is_active():
                    break
                continue
            sock = socket.create_connection(("127.0.0.1", 8099), timeout=10)
            threading.Thread(target=pipe, args=(chan, sock), daemon=True).start()
    finally:
        try:
            transport.cancel_port_forward("127.0.0.1", 8099)
        except Exception:
            pass
        client.close()


def main() -> None:
    import time

    env = load_env()
    while True:
        try:
            serve_once(env)
            print("USB tunnel closed; reconnecting", flush=True)
        except Exception as exc:
            print(f"USB tunnel error: {exc}; reconnecting", flush=True)
        time.sleep(2)


if __name__ == "__main__":
    main()
