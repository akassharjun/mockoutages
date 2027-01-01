start-postgres
psql -qd shop <<'SQL'
create table orders (id serial primary key, customer_id int not null, total numeric not null);
insert into orders (customer_id, total)
  select (random() * 20000)::int, (random() * 500)::numeric(8, 2) from generate_series(1, 300000);
analyze orders;
SQL
