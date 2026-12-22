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
inode=$(awk '$2 ~ /:1FA3$/ && $4=="0A" {print $10}' /proc/net/tcp)
echo inode:$inode
for p in /proc/[0-9]*; do
  if ls -l "$p/fd" 2>/dev/null | grep -q "socket:\[$inode\]"; then
    echo holder:${p#/proc/}
    tr '\0' ' ' < "$p/cmdline"; echo
  fi
done
ps | grep -E 'dropbear|sshd|daily-rm|xochitl' | grep -v grep
"""
    stdin, stdout, stderr = client.exec_command(cmd)
    print(stdout.read().decode())
    err = stderr.read().decode()
    if err:
        print(err)
    client.close()


if __name__ == "__main__":
    main()
