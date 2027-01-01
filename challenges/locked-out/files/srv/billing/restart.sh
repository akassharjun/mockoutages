#!/usr/bin/env bash
pkill -u app -f billing.py; sleep 0.5
nohup runuser -u app -- python3 /srv/billing/billing.py >> /srv/billing/billing.log 2>&1 &
sleep 1; echo "restart requested, check the log"
