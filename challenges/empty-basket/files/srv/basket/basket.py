"""Keeps each customer's basket in Redis, as a list called basket:<customer>."""
import logging
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import redis

logging.basicConfig(filename="/srv/basket/basket.log", format="%(asctime)s %(message)s")
store = redis.Redis(decode_responses=True)


class Handler(BaseHTTPRequestHandler):
    def reply(self, status, text):
        self.send_response(status)
        self.end_headers()
        self.wfile.write((text + "\n").encode())

    def do_GET(self):  # /<customer>
        self.reply(200, ", ".join(store.lrange("basket:" + self.path[1:], 0, -1)))

    def do_POST(self):  # /<customer>/<item>
        customer, item = self.path[1:].split("/")
        try:
            store.rpush("basket:" + customer, item)
            self.reply(200, "added " + item)
        except redis.RedisError as error:
            logging.error("cannot save the basket of %s: %s", customer, error)
            self.reply(500, "sorry, something went wrong")

    def log_message(self, *args):
        pass


ThreadingHTTPServer(("127.0.0.1", 8084), Handler).serve_forever()
