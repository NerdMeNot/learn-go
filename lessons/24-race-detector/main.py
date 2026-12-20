import threading

lock = threading.Lock()
total = 0


def work():
    global total
    for _ in range(100_000):
        with lock:
            total += 1


# Four threads each add 1 to one shared total, 100,000 times.
threads = [threading.Thread(target=work) for _ in range(4)]
for t in threads:
    t.start()
for t in threads:
    t.join()
print("total:", total)
