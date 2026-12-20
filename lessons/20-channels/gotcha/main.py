import queue


def check(name: str) -> str:
    return name + ": ok"


results: queue.Queue = queue.Queue()
for name in ["ana", "ben"]:
    results.put(check(name))  # queue the result for later

while not results.empty():
    print(results.get())
