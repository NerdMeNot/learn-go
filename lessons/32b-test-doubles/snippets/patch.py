import time
from unittest import mock


def greeting():
    hour = time.gmtime(time.time()).tm_hour
    return "Good morning" if hour < 12 else "Good afternoon"


# patch replaces time.time for all code while the block runs, then puts it back.
# Go cannot do this to a function: the seam has to be in the code (a now field).
with mock.patch("time.time", return_value=13 * 3600):  # 1970-01-01 13:00 UTC
    print("patched:", greeting())
print("time.time restored:", time.time() > 13 * 3600)
