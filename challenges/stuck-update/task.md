Open the database with `psql shop`. This update hangs forever:

```sql
update accounts set balance = balance + 10 where id = 1;
```

**Goal:** it finishes, without restarting Postgres.

You will want two shells. Open the second one with the **+** above the terminal.
