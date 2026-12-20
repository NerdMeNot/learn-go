import queue
import threading
import time


def search(query):
    time.sleep(0.2)  # a slow backend
    return "results for " + query


def search_with_timeout(query, limit):
    q = queue.Queue()  # no size limit: put never waits
    threading.Thread(target=lambda: q.put(search(query))).start()
    try:
        return q.get(timeout=limit), None
    except queue.Empty:
        return None, "search timed out"


print("threads at start:", threading.active_count())
for q in ["go", "select", "timeout"]:
    _, err = search_with_timeout(q, 0.05)
    print(f"{q}: {err}")
time.sleep(1)  # long after every search has finished
print("threads a second later:", threading.active_count())
