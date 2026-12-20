import re
import threading
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        m = re.fullmatch(r"/hello/([^/]+)", self.path)
        if not m:
            self.send_error(404)
            return
        body = f"hello, {m[1]}\n".encode()
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass


server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)  # a free port
threading.Thread(target=server.serve_forever, daemon=True).start()

for path in ["/hello/ana", "/bye"]:
    try:
        with urllib.request.urlopen(f"http://127.0.0.1:{server.server_port}{path}", timeout=5) as resp:
            print(f"{path} -> {resp.status} {resp.read()!r}")
    except urllib.error.HTTPError as e:
        print(f"{path} -> {e.code} (urllib raises for an error status)")
server.shutdown()
