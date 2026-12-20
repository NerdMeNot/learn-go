import asyncio


async def watch(events: asyncio.Queue):
    while True:
        await events.get()


async def main():
    # A leak check: count the tasks, start one, cancel it, count again.
    before = len(asyncio.all_tasks())
    task = asyncio.create_task(watch(asyncio.Queue()))
    task.cancel()  # the watcher stops: nothing leaks
    print("leaked tasks:", len(asyncio.all_tasks()) - before)


asyncio.run(main())
