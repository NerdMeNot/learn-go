import threading


class Queue:
    """A bounded queue: put waits while it is full, get waits while it is empty."""

    def __init__(self, limit):
        lock = threading.Lock()
        self.not_full = threading.Condition(lock)  # two conditions, one lock
        self.not_empty = threading.Condition(lock)
        self.items = []
        self.limit = limit

    def put(self, item):
        with self.not_full:
            while len(self.items) == self.limit:  # a loop: check again after waking
                self.not_full.wait()
            self.items.append(item)
            self.not_empty.notify()

    def get(self):
        with self.not_empty:
            while not self.items:
                self.not_empty.wait()
            item = self.items.pop(0)
            self.not_full.notify()
            return item


q = Queue(2)
sums = [0, 0]


def producer(p):
    for i in range(50):
        q.put(p * 100 + i)


def consumer(c):
    for _ in range(50):
        sums[c] += q.get()


threads = [threading.Thread(target=producer, args=(p,)) for p in range(2)]
threads += [threading.Thread(target=consumer, args=(c,)) for c in range(2)]
for t in threads:
    t.start()
for t in threads:
    t.join()
print("total of the 100 items:", sum(sums))
print("left in the queue:", len(q.items))
