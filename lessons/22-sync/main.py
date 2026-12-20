import threading


class Visits:
    def __init__(self):
        self._lock = threading.Lock()  # guards by_page
        self.by_page = {}

    def record(self, page):
        with self._lock:
            self.by_page[page] = self.by_page.get(page, 0) + 1

    def count(self, page):
        with self._lock:
            return self.by_page.get(page, 0)


visits = Visits()


def worker():
    for i in range(1000):
        visits.record("/home")
        if i % 2 == 0:
            visits.record("/about")


threads = [threading.Thread(target=worker) for _ in range(4)]
for t in threads:
    t.start()
for t in threads:
    t.join()
print("/home:", visits.count("/home"))
print("/about:", visits.count("/about"))
