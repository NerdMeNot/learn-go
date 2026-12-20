import threading
from concurrent.futures import ThreadPoolExecutor

print("threads before:", threading.active_count())

# Three workers; leaving the with block waits for them and shuts them down.
with ThreadPoolExecutor(max_workers=3) as pool:
    squares = sorted(pool.map(lambda n: n * n, range(1, 6)))

print("squares:", squares)
print("threads after:", threading.active_count())
