"""Probe whether the tablet still accepts a reverse TCP forward."""
from pathlib import Path
import paramiko

ROOT = Path(__file__).resolve().parents[1]


def load_env():
    env = {}
    for line in (ROOT / ".env").read_text(encoding="utf-8").splitlines():
        line = line.strip()
        if line and not line.startswith("#") and "=" in line:
            k, v = line.split("=", 1)
            env[k.strip()] = v.strip()
    return env


def main():
    env = load_env()
    client = paramiko.SSHClient()
    client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    client.connect(env.get("remarkable_ip", "10.11.99.1"), username="root", password=env.get("remarkable_pw", ""), timeout=10, allow_agent=False, look_for_keys=False)
    transport = client.get_transport()
    for host, port in [("127.0.0.1", 8099), ("", 8099), ("127.0.0.1", 18199), ("localhost", 8099)]:
        try:
            transport.request_port_forward(host, port)
            print(f"ok {host!r}:{port}")
            transport.cancel_port_forward(host, port)
        except Exception as e:
            print(f"fail {host!r}:{port}: {e}")
    client.close()


if __name__ == "__main__":
    main()
