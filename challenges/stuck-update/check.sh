[ "$(psql -Atd shop -c "select pg_postmaster_start_time()")" = "$(cat /run/postgres-started)" ] || { echo "Postgres was restarted. Reset the incident and try again"; exit 1; }
psql -qd shop -c "set lock_timeout='2s'" -c "update accounts set balance = balance where id = 1" >/dev/null 2>&1 || { echo "The row is still locked"; exit 1; }
