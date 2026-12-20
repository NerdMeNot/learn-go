import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.atomic.AtomicLong;

public class Main {
    static class Limiter {
        final long limit;
        final AtomicLong used = new AtomicLong();

        Limiter(long limit) { this.limit = limit; }

        boolean allow() {
            if (used.get() < limit) {
                used.incrementAndGet();
                return true;
            }
            return false;
        }
    }

    public static void main(String[] args) throws Exception {
        int over = 0;
        for (int round = 0; round < 1000; round++) {
            Limiter limiter = new Limiter(100);
            AtomicLong admitted = new AtomicLong();
            AtomicInteger ready = new AtomicInteger(); // the four handlers start together
            Thread[] threads = new Thread[4];
            for (int t = 0; t < 4; t++) {
                threads[t] = new Thread(() -> {
                    ready.incrementAndGet();
                    while (ready.get() < 4) Thread.onSpinWait();
                    for (int i = 0; i < 100; i++) if (limiter.allow()) admitted.incrementAndGet();
                });
                threads[t].start();
            }
            for (Thread t : threads) t.join();
            if (admitted.get() > 100) over++;
        }
        System.out.println("rounds that let in more than 100 requests: " + over + " of 1000");
    }
}
