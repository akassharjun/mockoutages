start-postgres
psql -qd shop -c "create table accounts (id int primary key, balance int not null); insert into accounts values (1, 100), (2, 100)"
psql -Atd shop -c "select pg_postmaster_start_time()" > /run/postgres-started
nohup python3 /srv/import/holder.py >/dev/null 2>&1 &
sleep 1.5
