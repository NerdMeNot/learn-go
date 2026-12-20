import timeit

text = "the quick brown fox jumps over the lazy dog\n" * 100


def count_fields(s):
    return len(s.split())


def count_words(s):
    n, in_word = 0, False
    for ch in s:
        space = ch in " \n\t"
        if not space and not in_word:
            n += 1
        in_word = not space
    return n


for f in (count_fields, count_words):
    runs, total = timeit.Timer(lambda: f(text)).autorange()
    print(f"{f.__name__}: {total / runs * 1e9:.0f} ns per call ({runs} runs)")
