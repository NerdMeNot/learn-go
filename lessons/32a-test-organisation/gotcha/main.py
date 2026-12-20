import sys


def run():
    print("tests ran")
    return 0


print("setup")
try:
    sys.exit(run())  # raises SystemExit, so finally still runs
finally:
    print("teardown")
