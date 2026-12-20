import cProfile
import pstats


def is_prime(n):
    d = 2
    while d * d <= n:
        if n % d == 0:
            return False
        d += 1
    return n >= 2


def count_primes(limit):
    return sum(1 for n in range(limit) if is_prime(n))


profiler = cProfile.Profile()  # deterministic: it records every call, not samples
profiler.enable()
primes = count_primes(300_000)
profiler.disable()
print("primes below 300,000:", primes)

stats = pstats.Stats(profiler).stats  # (file, line, name) -> (calls, ..., own time, total time, callers)
total = sum(s[2] for s in stats.values())
name, own = max(((key[2], s[2]) for key, s in stats.items()), key=lambda x: x[1])
print("hottest function:", name)
print("more than 80% of the time:", own / total > 0.8)
