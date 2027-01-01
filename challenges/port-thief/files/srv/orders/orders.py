import sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

port, message = int(sys.argv[1]), sys.argv[2]

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
        self.wfile.write((message + "\n").encode())

ThreadingHTTPServer(("127.0.0.1", port), Handler).serve_forever()
