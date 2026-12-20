import queue
import threading

DONE = object()  # a sentinel: queues have no "closed" state


def produce(text: str, out: queue.Queue) -> None:
    for w in text.split():
        out.put(w)
    out.put(DONE)


words: queue.Queue = queue.Queue()
threading.Thread(target=produce, args=("share memory by communicating", words)).start()

while (w := words.get()) is not DONE:
    print("got:", w)

try:
    words.get_nowait()
except queue.Empty:
    print("after the sentinel: the queue is empty")
