The reports app kept every free connection open, although it never uses more than 3.

```sql
show max_connections;                     -- 20, of which 3 are reserved for superusers
select application_name, state, count(*) from pg_stat_activity group by 1, 2;
```

```
nano /srv/reports/reports.ini             # pool_size = 3
/srv/reports/restart.sh
```

Ending the connections with `pg_terminate_backend` helps for about a second. The app opens them again.

**Why:** every Postgres connection is a separate process with its own memory, so the number is limited.
Apps share that number: add up the pool size of every copy of every app, and keep the sum below
`max_connections`. Raising the limit needs a restart and costs memory. With many apps, a *connection
pooler* such as PgBouncer shares a few connections between all of them. You could still log in
because you are a superuser, and Postgres keeps a few connections free for that.
