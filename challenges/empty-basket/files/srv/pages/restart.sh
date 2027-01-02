#!/usr/bin/env bash
pkill -f pages.py; sleep 0.5
nohup python3 /srv/pages/pages.py >/dev/null 2>&1 &
sleep 1; echo "restarted, log: /srv/pages/pages.log"
