import threading

count = 0


def worker():
    global count
    for _ in range(100_000):
        count += 1  # no lock


threads = [threading.Thread(target=worker) for _ in range(4)]
for t in threads:
    t.start()
for t in threads:
    t.join()
print("count:", count, "(4 threads x 100000)")
