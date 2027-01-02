"""A small ingress: it sends each request to a ready pod behind the Service "shop".

It reads the real EndpointSlices from Kubernetes. The pods in this lab are simulated, so instead of
connecting to one, it answers with the name of the app that the chosen pod belongs to.
"""
import itertools
import json
import subprocess
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

turn = itertools.count()


def kubectl(*args):
    return json.loads(subprocess.check_output(["kubectl", "-n", "shop", "get", *args, "-o", "json"]))


def ready_pods():
    slices = kubectl("endpointslices", "-l", "kubernetes.io/service-name=shop")["items"]
    return sorted(e["targetRef"]["name"] for s in slices for e in s["endpoints"] or []
                  if e["conditions"].get("ready") and "targetRef" in e)


class Edge(BaseHTTPRequestHandler):
    def do_GET(self):
        try:
            pods = ready_pods()
            if pods:
                pod = kubectl("pod", pods[next(turn) % len(pods)])
                self.reply(200, "hello from " + pod["spec"]["containers"][0]["name"])
            else:
                self.reply(503, "503 no healthy upstream")
        except subprocess.CalledProcessError:
            self.reply(502, "502 cannot read the cluster")

    def reply(self, status, text):
        self.send_response(status)
        self.end_headers()
        self.wfile.write((text + "\n").encode())

    def log_message(self, *args):
        pass


ThreadingHTTPServer(("127.0.0.1", 8080), Edge).serve_forever()
