#!/usr/bin/env bash
nohup python3 /srv/orders/orders.py 8080 "orders ok" >> /srv/orders/orders.log 2>&1 &
sleep 1; echo "start requested, check the log"
