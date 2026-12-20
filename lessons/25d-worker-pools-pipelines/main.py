import asyncio

running = most = 0


async def shout(word):
    global running, most
    running += 1  # one event loop thread: no lock needed
    most = max(most, running)
    await asyncio.sleep(len(word) * 0.01)  # the slow part
    running -= 1
    return word.upper()


async def parallel_map(items, limit, f):
    slots = asyncio.Semaphore(limit)

    async def one(item):
        async with slots:
            return await f(item)

    async with asyncio.TaskGroup() as tg:  # waits for every task it started
        tasks = [tg.create_task(one(item)) for item in items]
    return [t.result() for t in tasks]  # in the order of the items


words = ["pipelines", "go", "worker", "fan", "out", "in"]
print(asyncio.run(parallel_map(words, 3, shout)))
print("calls at once, at most:", most)
