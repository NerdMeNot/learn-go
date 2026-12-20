import time
from concurrent.futures import FIRST_COMPLETED, ThreadPoolExecutor, wait


def fetch(mirror, delay):
    time.sleep(delay)
    return mirror


pool = ThreadPoolExecutor()
a = pool.submit(fetch, "mirror-a", 0.3)
b = pool.submit(fetch, "mirror-b", 0.03)

done, _ = wait([a, b], timeout=0.15, return_when=FIRST_COMPLETED)
if done:
    print("first answer:", done.pop().result())
else:
    print("no answer in 150ms")

c = pool.submit(fetch, "mirror-c", 0.5)
done, _ = wait([c], timeout=0.15)
if done:
    print("answer:", c.result())
else:
    print("mirror-c: no answer in 150ms")
pool.shutdown(wait=False)
