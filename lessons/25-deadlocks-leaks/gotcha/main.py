import queue
import threading


def query(replica):
    return "result from " + replica


def first(replicas):
    q = queue.Queue()  # unbounded: put never waits
    for r in replicas:
        threading.Thread(target=lambda r=r: q.put(query(r))).start()
    return q.get()


print("threads before:", threading.active_count())
for _ in range(5):
    first(["a", "b", "c"])
threading.Event().wait(0.05)
print("threads after:", threading.active_count())
