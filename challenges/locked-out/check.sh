[ "$(curl -sm3 localhost:8081)" = "billing ok" ] || { echo 'localhost:8081 does not answer "billing ok"'; exit 1; }
pgrep -u app -f billing.py >/dev/null || { echo "It works, but not as the user app"; exit 1; }
[ -z "$(find /srv/billing/config.ini -perm /007)" ] || { echo "It works, but every user can access the secret config"; exit 1; }
