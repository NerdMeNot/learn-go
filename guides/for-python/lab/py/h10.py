import threading


def numbers():
    n = 0
    while True:
        yield n
        n += 1


def first_even():
    for n in numbers():
        if n > 0 and n % 2 == 0:
            return n  # the generator is left unfinished, and collected


print("threads before:", threading.active_count())
for _ in range(3):
    print(first_even())
print("threads after:", threading.active_count())
