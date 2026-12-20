import asyncio


async def fetch(name, took):
    await asyncio.sleep(took)
    return f"{name}: done"


async def main():
    # One deadline, 100ms from now, for everything inside the block.
    try:
        async with asyncio.timeout(0.1):
            print(await fetch("fast", 0.01))
            print(await fetch("slow", 0.5))
    except TimeoutError:
        print("slow: TimeoutError")


asyncio.run(main())
