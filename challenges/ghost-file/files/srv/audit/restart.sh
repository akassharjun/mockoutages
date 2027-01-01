#!/usr/bin/env bash
pkill -f audit.py; sleep 0.5
nohup python3 /srv/audit/audit.py >/dev/null 2>&1 &
sleep 1; echo "restarted"
