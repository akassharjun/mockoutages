mkdir /logs/sessions
python3 - <<'EOF'
import errno, os, secrets, time

def session(age_hours):
    name = secrets.token_hex(8)
    path = "/logs/sessions/" + name
    with open(path, "x") as f:
        f.write("customer=1\n")
    when = time.time() - age_hours * 3600
    os.utime(path, (when, when))
    return name

with open("/run/active-sessions", "w") as active:
    for i in range(50):
        active.write(session(i / 5) + "\n")  # up to 10 hours old
try:
    for i in range(10**5):
        session(72 + i % 1000)
except OSError as e:
    if e.errno != errno.ENOSPC:
        raise
EOF
nohup python3 /srv/login/login.py >/dev/null 2>&1 &
sleep 1
