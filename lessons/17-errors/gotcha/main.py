def load_config(path: str) -> bytes:
    try:
        with open(path, "rb") as f:
            return f.read()
    except OSError as e:
        e.add_note("while loading config")  # adds context, keeps the type
        raise


try:
    data = load_config("app.json")
    print("config:", len(data), "bytes")
except FileNotFoundError:
    print("no config file, using defaults")
