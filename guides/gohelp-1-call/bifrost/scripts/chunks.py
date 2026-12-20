# chunks.py: read stdin as it arrives and say when. First byte, how many pieces, last byte.
import sys, time

t0 = time.time()
n, first, last = 0, None, None
while True:
    b = sys.stdin.buffer.read1(4096)
    if not b:
        break
    last = time.time() - t0
    first = first if first is not None else last
    n += 1
print(f"first bytes after {first:.2f}s, {n} pieces, last after {last:.2f}s")
