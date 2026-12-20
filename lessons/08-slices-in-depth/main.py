queue = []
queue.extend(["a", "b", "c"])
print("queue:", queue, "len:", len(queue))

next_item = queue.pop(0)  # drop the first element
print("next:", next_item, "rest:", queue)

more = ["d", "e"]
queue.extend(more)
print("queue:", queue)

backup = queue.copy()
queue[0] = "B"
print("queue:", queue, "backup:", backup)

del queue[1]
print("after delete:", queue)
