import os
import signal
import threading
import time
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        os.kill(os.getpid(), signal.SIGTERM)  # a deploy starts while this request runs
        time.sleep(0.2)
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b"your order is saved")

    def log_message(self, *args):
        pass


srv = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
# shutdown() must not run in the thread that runs serve_forever, so the handler starts one.
signal.signal(signal.SIGTERM, lambda *a: threading.Thread(target=srv.shutdown).start())


def client():
    url = f"http://127.0.0.1:{srv.server_address[1]}"
    try:
        print("client got:", urllib.request.urlopen(url).read().decode())
    except Exception as e:
        print("client:", e)


threading.Thread(target=client, daemon=True).start()
srv.serve_forever()  # returns once shutdown() has stopped the loop
srv.server_close()
print("server stopped")
