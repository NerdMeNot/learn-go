import threading

counter = 0


def work():
    global counter
    for _ in range(1_000_000):
        counter += 1  # read, add, write: three steps


threads = [threading.Thread(target=work) for _ in range(2)]
for t in threads:
    t.start()
for t in threads:
    t.join()
print("counter:", counter)
