# Parse a number from input, and report the failure.
for s in ["42", "forty-two"]:
    try:
        n = int(s)
        print(f"{s!r}: got {n}")
    except ValueError as e:
        print(f"{s!r}: failed: {e}")
