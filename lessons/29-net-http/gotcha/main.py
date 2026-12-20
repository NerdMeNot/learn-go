import threading
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


class Balance(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.headers.get("Authorization") != "Bearer secret-token":
            self.send_error(401, "unauthorized")
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b"balance: 1024.50\n")

    def log_message(self, *args):
        pass  # keep the output to what the client sees


server = ThreadingHTTPServer(("127.0.0.1", 0), Balance)
threading.Thread(target=server.serve_forever, daemon=True).start()

try:
    with urllib.request.urlopen(f"http://127.0.0.1:{server.server_port}/") as resp:
        print("status:", resp.status)
        print("body:", resp.read())
except urllib.error.HTTPError as e:
    print("status:", e.code)
    print("body:", e.read())
server.shutdown()
