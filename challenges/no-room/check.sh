[ "$(curl -sm3 localhost:8087/login)" = "login ok" ] || { echo "localhost:8087/login does not answer \"login ok\""; exit 1; }
while read -r name; do
  [ -e "/logs/sessions/$name" ] || { echo "A session from the last 24 hours is gone, so that customer was logged out. Reset the incident and try again"; exit 1; }
done < /run/active-sessions
free=$(df --output=iavail /logs | tail -1 | tr -d ' ')
[ "$free" -ge 1000 ] || { echo "Logins work, but there is only room for $free more"; exit 1; }
