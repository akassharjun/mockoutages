cat > /srv/tickets/buy.py <<'PY'
import time

def buy(conn):
    cur = conn.cursor()
    time.sleep(0.05)
    cur.execute("update tickets set stock = stock - 1 where id = 1 and stock > 0")
    conn.commit()
    return cur.rowcount == 1
PY
