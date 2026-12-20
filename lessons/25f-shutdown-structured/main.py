import asyncio
import os
import signal


async def main():
    stopping = asyncio.Event()
    # The loop runs the callback when SIGTERM arrives, instead of exiting.
    asyncio.get_running_loop().add_signal_handler(signal.SIGTERM, stopping.set)

    jobs = asyncio.Queue()

    async def worker():  # finishes the job in hand, then stops
        while True:
            get = asyncio.ensure_future(jobs.get())
            stop = asyncio.ensure_future(stopping.wait())
            done, _ = await asyncio.wait({get, stop}, return_when=asyncio.FIRST_COMPLETED)
            if get not in done:
                get.cancel()
                print("worker: stopping")
                return
            stop.cancel()
            await asyncio.sleep(0.05)  # the job
            print("worker: finished job", get.result())

    async with asyncio.TaskGroup() as tg:  # main owns the worker: waits for it
        tg.create_task(worker())
        for n in range(1, 4):
            await jobs.put(n)
        await asyncio.sleep(0.12)  # job 3 is running...
        os.kill(os.getpid(), signal.SIGTERM)  # ...when Kubernetes or Ctrl-C sends the signal
    print("main: clean exit")


asyncio.run(main())
