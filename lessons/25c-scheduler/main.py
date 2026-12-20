import asyncio
import time


def os_threads():
    with open("/proc/self/status") as f:
        for line in f:
            if line.startswith("Threads:"):
                return line.split()[1]


async def main():
    tasks = 1000
    start = time.monotonic()
    waits = [asyncio.create_task(asyncio.sleep(1)) for _ in range(tasks)]  # waiting, not computing
    await asyncio.sleep(0)  # let every task start its sleep
    print("tasks waiting:", tasks)
    print("OS threads:", os_threads())
    await asyncio.gather(*waits)
    print("all done in under 2s:", time.monotonic() - start < 2)


asyncio.run(main())
