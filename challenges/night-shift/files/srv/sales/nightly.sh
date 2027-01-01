#!/usr/bin/env bash
# Adds up the sales of the day for the finance team.
set -euo pipefail
cd /srv/sales
sales-total orders.csv > total.new
mv total.new total.txt
echo "report written"
