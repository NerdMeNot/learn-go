import tracemalloc


def load(i):
    return bytes([i % 256]) * (1 << 20)  # a 1 MiB file, read whole


def header(i):
    return load(i)[:64]  # slicing bytes copies the 64 bytes


tracemalloc.start()
headers = [header(i) for i in range(100)]
print("headers kept:", len(headers), "x", len(headers[0]), "bytes")
print("memory still traced, under 1 MB:", tracemalloc.get_traced_memory()[0] < (1 << 20))
