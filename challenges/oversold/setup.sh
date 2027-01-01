start-postgres
psql -qd shop -c "create table tickets (id int primary key, stock int not null); insert into tickets values (1, 10)"
