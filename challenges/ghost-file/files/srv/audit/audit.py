import sys
from http.server import BaseHTTPRequestHandler, HTTPServer

log = open("/logs/audit.log", "a")
if "--debug" in sys.argv:
    for _ in range(50):
        log.write("x" * 1024 * 1024)
log.flush()

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b"audit ok\n")

HTTPServer(("127.0.0.1", 8082), Handler).serve_forever()
