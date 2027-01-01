import psycopg2
from http.server import BaseHTTPRequestHandler, HTTPServer

def sign_up():
    db = psycopg2.connect("dbname=shop application_name=signup")
    try:
        with db, db.cursor() as cur:
            cur.execute("insert into signups default values")
    finally:
        db.close()

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        try:
            sign_up()
            status, body = 200, "signup ok"
        except psycopg2.Error as e:
            status, body = 500, str(e).strip()
        self.send_response(status)
        self.end_headers()
        self.wfile.write((body + "\n").encode())

HTTPServer(("127.0.0.1", 8085), Handler).serve_forever()
