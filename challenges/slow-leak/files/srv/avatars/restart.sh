#!/usr/bin/env bash
pkill -f avatars.py; sleep 0.5
ulimit -n 64  # open files allowed for this service
nohup python3 -u /srv/avatars/avatars.py >/srv/avatars/avatars.log 2>&1 &
sleep 1; echo "restarted"
