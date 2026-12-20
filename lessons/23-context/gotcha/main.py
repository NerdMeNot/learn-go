import asyncio
import time


async def process(jobs):
    for _ in jobs:
        await asyncio.sleep(0.05)  # the work for one job


async def main():
    start = time.monotonic()
    err = None
    try:
        await asyncio.wait_for(process([None] * 10), timeout=0.1)
    except TimeoutError:
        err = "TimeoutError"
    print("err:", err)
    print("stopped near the 100ms deadline:", time.monotonic() - start < 0.2)


asyncio.run(main())
