class Sharder:
    def __init__(self, n):
        if n < 1:
            raise ValueError("sharder: need at least one shard")
        self.n = n

    def shard(self, key):
        return key % self.n


class Cache:
    def __init__(self):
        self.sharder = Sharder()  # a Sharder without its argument


s = Sharder(4)
print("shard:", s.shard(10))
c = Cache()
print("shard:", c.sharder.shard(10))
