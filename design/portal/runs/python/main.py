text = open("config.txt").read().strip()
port = int(text.removeprefix("port="))
print("starting server on port", port)
