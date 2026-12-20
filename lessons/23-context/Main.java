import java.util.concurrent.*;

public class Main {
    static String fetch(String name, long tookMs) throws InterruptedException {
        Thread.sleep(tookMs);
        return name + ": done";
    }

    record Call(String name, long took) {}

    public static void main(String[] args) throws Exception {
        var pool = Executors.newVirtualThreadPerTaskExecutor();
        // One deadline, 100ms from now; each wait gets what is left of it.
        long deadline = System.nanoTime() + 100_000_000L;
        for (var c : new Call[] {new Call("fast", 10), new Call("slow", 500)}) {
            Future<String> f = pool.submit(() -> fetch(c.name(), c.took()));
            try {
                System.out.println(f.get(deadline - System.nanoTime(), TimeUnit.NANOSECONDS));
            } catch (TimeoutException e) {
                f.cancel(true); // interrupts the sleeping task
                System.out.println(c.name() + ": TimeoutException");
            }
        }
        pool.shutdown();
    }
}
