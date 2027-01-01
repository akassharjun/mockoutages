start-postgres
createuser app
psql -qd shop -c "create table signups (id serial primary key, at timestamptz not null default now())" \
  -c "grant select, insert on signups to app" -c "grant usage on sequence signups_id_seq to app"
psql -Atd shop -c "select pg_postmaster_start_time()" > /run/postgres-started
nohup runuser -u app -- python3 /srv/signup/signup.py >/srv/signup/signup.log 2>&1 &
/srv/reports/restart.sh
