import cProfile
import pstats
import threading
import time

# Python has no contention profile. cProfile times calls with the wall clock, so the
# closest thing is the time it records for the call to acquire.
lock = threading.Lock()
lock.acquire()
threading.Timer(0.05, lock.release).start()  # another thread lets go after 50ms

profiler = cProfile.Profile()
profiler.enable()
lock.acquire()  # waits about 50ms
profiler.disable()

waited = sum(s[2] for key, s in pstats.Stats(profiler).stats.items() if "acquire" in key[2])
print("the 50ms wait shows in the profile:", waited > 0.03)
