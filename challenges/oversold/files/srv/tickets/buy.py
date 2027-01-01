import time

def buy(conn):
    """Buy one ticket. Return True if it worked, False if sold out."""
    cur = conn.cursor()
    cur.execute("select stock from tickets where id = 1")
    stock = cur.fetchone()[0]
    time.sleep(0.05)
    if stock <= 0:
        conn.rollback()
        return False
    cur.execute("update tickets set stock = %s where id = 1", (stock - 1,))
    conn.commit()
    return True
