import java.util.concurrent.atomic.AtomicLong;

public class Main {
    static class Stats {
        final AtomicLong requests = new AtomicLong();
        final AtomicLong slowest = new AtomicLong();

        void observe(long ms) {
            requests.incrementAndGet();
            slowest.accumulateAndGet(ms, Math::max); // a compare-and-set loop inside
        }
    }

    public static void main(String[] args) throws InterruptedException {
        Stats stats = new Stats();
        Thread[] threads = new Thread[4];
        for (int w = 0; w < 4; w++) {
            final int id = w;
            threads[w] = new Thread(() -> {
                for (int i = 0; i < 1000; i++) stats.observe((i * 7 + id * 13) % 997); // made-up latencies
            });
            threads[w].start();
        }
        for (Thread t : threads) t.join();
        System.out.println("requests: " + stats.requests.get());
        System.out.println("slowest: " + stats.slowest.get() + " ms");
    }
}
