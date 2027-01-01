[ "$(curl -sm3 localhost:8088)" = "shop ok" ] || { echo "localhost:8088 does not answer \"shop ok\" (status $(curl -sm3 -o /dev/null -w '%{http_code}' localhost:8088))"; exit 1; }
[ "$(curl -sm3 localhost:3000)" = "shop ok" ] || { echo "The shop app is no longer on port 3000"; exit 1; }
