import java.util.*;
import java.util.concurrent.*;

public class Main {
    public static void main(String[] args) throws Exception {
        System.out.println("threads before: " + Thread.activeCount());
        ExecutorService pool = Executors.newFixedThreadPool(3); // three workers
        List<Future<Integer>> futures = new ArrayList<>();
        for (int n = 1; n <= 5; n++) {
            final int x = n;
            futures.add(pool.submit(() -> x * x));
        }
        List<Integer> squares = new ArrayList<>();
        for (var f : futures) squares.add(f.get());
        pool.shutdown(); // without this, the idle workers keep the JVM running
        pool.awaitTermination(5, TimeUnit.SECONDS);
        Collections.sort(squares);
        System.out.println("squares: " + squares);
        System.out.println("threads after: " + Thread.activeCount());
    }
}
