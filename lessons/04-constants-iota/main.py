from enum import IntEnum

GREETING = "hello"  # a constant by convention only: nothing stops reassignment
MAX_RETRIES = 3


class Weekday(IntEnum):
    SUNDAY = 0
    MONDAY = 1
    TUESDAY = 2


KB = 1 << 10
MB = 1 << 20
GB = 1 << 30

print(GREETING, "- retries:", MAX_RETRIES)
print("Sunday:", Weekday.SUNDAY.value, "Tuesday:", Weekday.TUESDAY.value)
print("KB:", KB, "MB:", MB, "GB:", GB)
