There was no index on `customer_id`.

```sql
explain analyze select * from orders where customer_id = 4242;   -- Seq Scan
\d orders                                                          -- which indexes exist
create index on orders (customer_id);
explain analyze select * from orders where customer_id = 4242;   -- uses the index
```

**Why:** a B-tree index is a sorted structure that points to rows, so Postgres can jump to the
matches. The cost is disk space and slower writes, because each insert updates every index. If a
query matches a large share of the table, a sequential scan is often faster, so Postgres may ignore
the index. On a busy production table, look up `CREATE INDEX CONCURRENTLY`.
