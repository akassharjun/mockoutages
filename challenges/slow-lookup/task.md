Open the database with `psql shop`. This query reads the whole table to find a few rows:

```sql
select * from orders where customer_id = 4242;
```

**Goal:** Postgres uses an index for that query.

Look at the plan before and after with `explain analyze <query>;`
