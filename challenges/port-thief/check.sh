[ "$(curl -sm3 localhost:8080)" = "orders ok" ] || { echo 'localhost:8080 does not answer "orders ok"'; exit 1; }
