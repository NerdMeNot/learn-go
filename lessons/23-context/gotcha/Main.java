import java.util.concurrent.*;

public class Main {
    static void process(int jobs) throws InterruptedException {
        for (int i = 0; i < jobs; i++) {
            Thread.sleep(50); // the work for one job
        }
    }

    public static void main(String[] args) throws Exception {
        var pool = Executors.newSingleThreadExecutor();
        long start = System.nanoTime();
        Future<?> f = pool.submit(() -> { process(10); return null; });
        String err = "null";
        try {
            f.get(100, TimeUnit.MILLISECONDS);
        } catch (TimeoutException e) {
            err = "TimeoutException";
            f.cancel(true); // interrupt the worker
        }
        pool.shutdown();
        pool.awaitTermination(5, TimeUnit.SECONDS); // wait for the worker to really stop
        System.out.println("err: " + err);
        System.out.println("stopped near the 100ms deadline: " + ((System.nanoTime() - start) / 1_000_000 < 200));
    }
}
