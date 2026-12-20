from datetime import datetime, timezone


def stamp(t):
    return t.strftime("%Y-%m-%d %H:%M:%S")  # %H: 24-hour; %I would be 12-hour


opened = datetime(2026, 11, 28, 9, 15, tzinfo=timezone.utc)
closed = datetime(2026, 11, 28, 15, 30, tzinfo=timezone.utc)
print("opened:", stamp(opened))
print("closed:", stamp(closed))
