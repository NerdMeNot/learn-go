import time
from concurrent.futures import ThreadPoolExecutor


def word_count(text: str) -> int:
    time.sleep(0.05)  # stands in for slow work, such as fetching a page
    return len(text.split())


pages = ["go is fun", "goroutines are cheap", "a channel connects goroutines"]

with ThreadPoolExecutor() as pool:  # the with block waits for every task
    counts = list(pool.map(word_count, pages))

for i, n in enumerate(counts):
    print(f"page {i}: {n} words")
