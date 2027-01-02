"""Serves product pages. Making one is slow, so it keeps a copy in Redis, as page:<number>."""
import configparser
import logging
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import redis

logging.basicConfig(filename="/srv/pages/pages.log", format="%(asctime)s %(message)s")
config = configparser.ConfigParser()
config.read("/srv/pages/pages.ini")
ttl = config.getint("cache", "ttl")
store = redis.Redis()


def make(number):
    return f"<h1>Product {number}</h1>\n".encode() + b"<p>A very long description.</p>\n" * 1000


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):  # /<number>
        number = int(self.path[1:])
        page = None
        try:
            page = store.get(f"page:{number}")
            if page is None:
                page = make(number)
                store.set(f"page:{number}", page, ex=ttl or None)
        except redis.RedisError as error:
            logging.error("page %s is not cached: %s", number, error)
        self.send_response(200)
        self.end_headers()
        self.wfile.write(page or make(number))

    def log_message(self, *args):
        pass


ThreadingHTTPServer(("127.0.0.1", 8085), Handler).serve_forever()
