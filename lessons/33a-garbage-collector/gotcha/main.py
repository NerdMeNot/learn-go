import gc
import os


def rss_mb():
    with open("/proc/self/statm") as f:
        return int(f.read().split()[1]) * os.sysconf("SC_PAGE_SIZE") >> 20


def size(mb):
    return "under 50 MB" if mb < 50 else "150 MB or more"


cache = [bytes(range(256)) * 4 for _ in range(200_000)]  # a 200 MB spike
print("during the spike, RSS:", size(rss_mb()))
cache = None  # the reference count drops to zero: freed at once
gc.collect()
print("after dropping it, RSS:", size(rss_mb()))
