Every buyer read the same stock before anyone wrote. This is called a *lost update*.

```
python3 /srv/tickets/simulate.py           # more than 10 succeed
psql shop -c "select * from tickets"
nano /srv/tickets/buy.py
```

```python
def buy(conn):
    cur = conn.cursor()
    time.sleep(0.05)
    cur.execute("update tickets set stock = stock - 1 where id = 1 and stock > 0")
    conn.commit()
    return cur.rowcount == 1
```

**Why:** the update locks the row, and a waiting update checks `stock > 0` again after it gets the
lock. The check and the write can no longer be split. `select ... for update` also works: it locks the
row at the read, but holds the lock during the slow work. A Python lock would not help once you run
two copies of the app. That is why shared state is the hard part of horizontal scaling.
