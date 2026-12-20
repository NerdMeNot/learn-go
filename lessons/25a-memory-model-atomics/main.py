import threading

# Python's standard library has no atomic integers: a lock guards both fields.
class Stats:
    def __init__(self):
        self._lock = threading.Lock()
        self.requests = 0
        self.slowest = 0

    def observe(self, ms):
        with self._lock:
            self.requests += 1
            self.slowest = max(self.slowest, ms)


stats = Stats()


def handler(w):
    for i in range(1000):
        stats.observe((i * 7 + w * 13) % 997)  # made-up latencies, 0 to 996ms


threads = [threading.Thread(target=handler, args=(w,)) for w in range(4)]
for t in threads:
    t.start()
for t in threads:
    t.join()
print("requests:", stats.requests)
print("slowest:", stats.slowest, "ms")
