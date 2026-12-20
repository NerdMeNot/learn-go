import threading
import time


def save_report(total: int) -> None:
    time.sleep(0.05)  # stands in for slow work
    print("saved report: total", total)


total = sum([3, 4, 5])
threading.Thread(target=save_report, args=(total,)).start()  # save in the background
print("total:", total)
