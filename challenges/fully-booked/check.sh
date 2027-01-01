[ "$(psql -Atd shop -c "select pg_postmaster_start_time()")" = "$(cat /run/postgres-started)" ] || { echo "Postgres was restarted. Reset the incident and try again"; exit 1; }
sleep 3 # long enough for closed connections to come back
[ "$(curl -sm3 localhost:8085)" = "signup ok" ] || { echo 'localhost:8085 does not answer "signup ok", or not for long'; exit 1; }
[ "$(curl -sm3 localhost:8086)" = "reports ok" ] || { echo 'Sign-ups work, but localhost:8086 does not answer "reports ok"'; exit 1; }
[ "$(psql -Atd shop -c "select count(*) from pg_stat_activity where application_name = 'reports'")" -ge 3 ] || { echo "Sign-ups work, but the reports app has too few connections to run 3 reports at once"; exit 1; }
