import threading

class Limiter:
    def __init__(self, limit):
        self.limit = limit
        self.used = 0

    def allow(self):
        if self.used < self.limit:
            self.used += 1
            return True
        return False


over = 0
for _ in range(1000):
    limiter = Limiter(100)
    admitted = [0] * 4
    start = threading.Barrier(4)  # the four handlers start at the same moment

    def handler(i):
        start.wait()
        for _ in range(100):
            if limiter.allow():
                admitted[i] += 1

    threads = [threading.Thread(target=handler, args=(i,)) for i in range(4)]
    for t in threads:
        t.start()
    for t in threads:
        t.join()
    if sum(admitted) > 100:
        over += 1
print("rounds that let in more than 100 requests:", over, "of 1000")
