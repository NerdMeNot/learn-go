timeout = 0

# "init": set up the configuration before anything else uses it.
timeout = 5


class Client:
    def __init__(self, timeout: int) -> None:
        self.timeout = timeout


# client is made from the configuration.
client = Client(timeout)

print(f"client timeout: {client.timeout}s")
