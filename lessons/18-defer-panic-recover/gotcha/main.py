def process(items: list[str]) -> None:
    count = 0
    try:
        for item in items:
            print("item:", item)
            count += 1
    finally:
        print("processed", count, "items")


process(["a", "b", "c"])
