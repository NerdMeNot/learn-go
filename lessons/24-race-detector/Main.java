public class Main {
    static int total = 0;
    static final Object lock = new Object();

    public static void main(String[] args) throws InterruptedException {
        // Four threads each add 1 to one shared total, 100,000 times.
        Thread[] threads = new Thread[4];
        for (int t = 0; t < 4; t++) {
            threads[t] = new Thread(() -> {
                for (int i = 0; i < 100_000; i++) {
                    synchronized (lock) {
                        total++;
                    }
                }
            });
            threads[t].start();
        }
        for (Thread t : threads) t.join();
        System.out.println("total: " + total);
    }
}
