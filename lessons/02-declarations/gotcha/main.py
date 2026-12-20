def atoi(s):
    try:
        return int(s), None
    except ValueError as e:
        return 0, e


def total_of(fields):
    total = 0
    err = None
    for f in fields:
        n, err = atoi(f)  # assigns the err above: a loop is not a new scope
        if err is not None:
            break
        total += n
    return total, err


total, err = total_of(["10", "20", "x", "5"])
print("total:", total)
print("err:", err)
