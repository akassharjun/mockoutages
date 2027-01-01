import configparser
import threading
import time
import psycopg2
from http.server import BaseHTTPRequestHandler, HTTPServer

config = configparser.ConfigParser()
config.read("/srv/reports/reports.ini")
size = config.getint("database", "pool_size")
pool = []

def connect():
    db = psycopg2.connect("dbname=shop application_name=reports")
    db.autocommit = True
    return db

def query(db, sql):
    with db.cursor() as cur:
        cur.execute(sql)
        return cur.fetchone()[0]

def alive(db):
    try:
        return query(db, "select 1") == 1
    except psycopg2.Error:
        return False

def keep_pool_full():
    while True:
        pool[:] = [db for db in pool if alive(db)]
        try:
            while len(pool) < size:
                pool.append(connect())
        except psycopg2.OperationalError:
            pass  # no connection free, try again in a second
        time.sleep(1)

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        try:
            query(pool[0], "select count(*) from signups")
            status, body = 200, "reports ok"
        except (IndexError, psycopg2.Error) as e:
            status, body = 500, f"no report: {e}".strip()
        self.send_response(status)
        self.end_headers()
        self.wfile.write((body + "\n").encode())

threading.Thread(target=keep_pool_full, daemon=True).start()
HTTPServer(("127.0.0.1", 8086), Handler).serve_forever()
