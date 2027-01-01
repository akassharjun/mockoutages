#!/usr/bin/env bash
pkill -f reports.py; sleep 0.5
nohup runuser -u app -- python3 /srv/reports/reports.py >/srv/reports/reports.log 2>&1 &
sleep 1; echo "restarted"
