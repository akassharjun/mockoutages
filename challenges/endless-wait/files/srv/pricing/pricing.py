from http.server import BaseHTTPRequestHandler, HTTPServer
from urllib.request import urlopen

class Handler(BaseHTTPRequestHandler):
    def reply(self, status, body):
        self.send_response(status)
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if self.path == "/health":
            self.reply(200, b"ok\n")
            return
        price = urlopen("http://127.0.0.1:9200").read()
        self.reply(200, price)

HTTPServer(("127.0.0.1", 8083), Handler).serve_forever()
