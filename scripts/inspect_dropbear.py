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
    cmd = r"""
for p in 4372 4497 4490 4415; do
  if [ -d /proc/$p ]; then
    echo PID:$p PPID:$(awk '/^PPid:/{print $2}' /proc/$p/status) START:$(awk '{print $22}' /proc/$p/stat)
    tr '\0' ' ' < /proc/$p/cmdline; echo
  fi
done
"""
    stdin, stdout, stderr = client.exec_command(cmd)
    print(stdout.read().decode())
    print(stderr.read().decode())
    client.close()


if __name__ == "__main__":
    main()
