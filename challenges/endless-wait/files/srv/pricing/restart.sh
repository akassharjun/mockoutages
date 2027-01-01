#!/usr/bin/env bash
pkill -f pricing.py; sleep 0.5
nohup python3 /srv/pricing/pricing.py >> /srv/pricing/pricing.log 2>&1 &
sleep 1; echo "restarted, log: /srv/pricing/pricing.log"
