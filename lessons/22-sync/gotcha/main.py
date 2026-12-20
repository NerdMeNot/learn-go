import threading


class Counter:
    def __init__(self):
        self.lock = threading.Lock()
        self.n = 0

    def inc(self):  # self is the object itself, never a copy
        with self.lock:
            self.n += 1


c = Counter()


def worker():
    for _ in range(250):
        c.inc()


threads = [threading.Thread(target=worker) for _ in range(4)]
for t in threads:
    t.start()
for t in threads:
    t.join()
print("count:", c.n)
