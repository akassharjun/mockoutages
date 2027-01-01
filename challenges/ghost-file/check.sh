used=$(df --output=pcent /logs | tail -1 | tr -dc 0-9)
[ "$used" -lt 20 ] || { echo "/logs is still $used% used"; exit 1; }
[ "$(curl -sm3 localhost:8082)" = "audit ok" ] || { echo 'Space is free, but localhost:8082 does not answer "audit ok"'; exit 1; }
