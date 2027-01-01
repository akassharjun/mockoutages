pgrep -x cron >/dev/null || { echo "cron is not running"; exit 1; }
rm -f /srv/sales/total.txt
crontab -l 2>/dev/null | python3 -c '
import re, subprocess, sys
# The environment of a cron job, before the crontab changes it. See man 5 crontab.
env = {"HOME": "/root", "LOGNAME": "root", "SHELL": "/bin/sh", "PATH": "/usr/bin:/bin"}
jobs = 0
for line in sys.stdin:
    line = line.strip()
    if setting := re.match(r"(\w+)\s*=\s*(.*)", line):
        env[setting[1]] = setting[2].strip("\"\x27")
    elif job := re.match(r"0?0\s+0?3\s+\*\s+\*\s+\*\s+(.+)", line):
        jobs += 1
        subprocess.run([env["SHELL"], "-c", job[1].replace("\\%", "%")], env=env, cwd=env["HOME"], timeout=20,
                       stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
sys.exit(jobs == 0)
' 2>/dev/null || { echo "The crontab of root has no job at 03:00 that runs to its end. Look at crontab -l"; exit 1; }
[ "$(cat /srv/sales/total.txt 2>/dev/null)" = "total 1250" ] || { echo "The 03:00 job ran the way cron runs it, and did not write the right total to /srv/sales/total.txt"; exit 1; }
