grep -q "time.sleep" /srv/tickets/buy.py || { echo "Put the time.sleep back in buy()"; exit 1; }
for _ in 1 2 3; do
  out=$(python3 /srv/tickets/simulate.py 2>&1 | tail -1)
  [ "$out" = "sold 10, stock left 0" ] || { echo "$out"; exit 1; }
done
