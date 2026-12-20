import asyncio


async def main():
    jobs = asyncio.Queue()
    results = asyncio.Queue()  # no maxsize: put never waits

    async def worker():
        while (n := await jobs.get()) is not None:
            await results.put(n * n)

    for n in range(1, 11):
        jobs.put_nowait(n)
    for _ in range(3):
        jobs.put_nowait(None)  # one stop marker per worker

    async with asyncio.TaskGroup() as tg:  # wait for the workers to finish...
        for _ in range(3):
            tg.create_task(worker())
    total = 0
    while not results.empty():  # ...then add up what they sent
        total += results.get_nowait()
    print("sum of squares:", total)


asyncio.run(main())
