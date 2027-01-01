import secrets
from http.server import BaseHTTPRequestHandler, HTTPServer

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        try:
            with open(f"/logs/sessions/{secrets.token_hex(8)}", "x") as f:
                f.write("customer=1\n")
            status, body = 200, "login ok"
        except OSError as e:
            status, body = 500, f"cannot save the session: {e.strerror}"
        self.send_response(status)
        self.end_headers()
        self.wfile.write((body + "\n").encode())

HTTPServer(("127.0.0.1", 8087), Handler).serve_forever()
