import sys, threading
import psycopg2
sys.path.insert(0, "/srv/tickets")
sys.dont_write_bytecode = True
from buy import buy

DSN = "dbname=shop"
setup = psycopg2.connect(DSN)
setup.autocommit = True
setup.cursor().execute("update tickets set stock = 10 where id = 1")

results = []
gate = threading.Barrier(20)

def person():
    conn = psycopg2.connect(DSN)
    gate.wait()
    results.append(buy(conn))
    conn.close()

threads = [threading.Thread(target=person) for _ in range(20)]
[t.start() for t in threads]
[t.join() for t in threads]
cur = setup.cursor()
cur.execute("select stock from tickets where id = 1")
print(f"sold {sum(map(bool, results))}, stock left {cur.fetchone()[0]}")
