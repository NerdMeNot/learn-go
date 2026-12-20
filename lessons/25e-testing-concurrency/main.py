import time
import unittest
from unittest import mock


class Cache:
    """Keeps each value for ttl seconds after it was set. Reads time.monotonic()."""

    def __init__(self, ttl):
        self.ttl, self.data = ttl, {}

    def set(self, key, value):
        self.data[key] = (value, time.monotonic() + self.ttl)

    def get(self, key):
        value, expires = self.data.get(key, (None, 0))
        return value if time.monotonic() <= expires else None


class CacheTest(unittest.TestCase):
    def test_expiry(self):
        now = [1000.0]  # a fake clock the test moves by hand
        with mock.patch("time.monotonic", lambda: now[0]):
            c = Cache(ttl=600)
            c.set("session", "ana")
            now[0] += 600
            self.assertEqual(c.get("session"), "ana")
            now[0] += 1e-9
            self.assertIsNone(c.get("session"))


if __name__ == "__main__":
    unittest.main(verbosity=2)
