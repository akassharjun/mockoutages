from http.server import BaseHTTPRequestHandler, HTTPServer

config = open("/srv/billing/config.ini").read()

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b"billing ok\n")

HTTPServer(("127.0.0.1", 8081), Handler).serve_forever()
