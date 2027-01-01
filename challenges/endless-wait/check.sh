s=$(curl -sm2 -o /dev/null -w '%{http_code}' localhost:8083/price)
[ "$s" = 503 ] || { echo "/price gave status $s within 2 seconds (000 means no answer). Did you restart the app?"; exit 1; }
[ "$(curl -sm2 localhost:8083/health)" = ok ] || { echo "/health does not answer"; exit 1; }
pgrep -f supplier.py >/dev/null || { echo "Leave the supplier running. The app has to cope with it."; exit 1; }
