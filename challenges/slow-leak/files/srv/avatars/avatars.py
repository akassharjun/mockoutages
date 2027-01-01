import os
import sys
from http.server import BaseHTTPRequestHandler, HTTPServer

def load(path):
    fd = os.open(path, os.O_RDONLY)
    return os.read(fd, 1024 * 1024)

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        try:
            status, body = 200, load("/srv/avatars/avatar.txt")
        except OSError as e:
            print("cannot load the avatar:", e, file=sys.stderr)
            status, body = 500, b"error\n"
        self.send_response(status)
        self.end_headers()
        self.wfile.write(body)

HTTPServer(("127.0.0.1", 8084), Handler).serve_forever()
