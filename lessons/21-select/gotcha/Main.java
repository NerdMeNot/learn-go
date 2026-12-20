import java.util.concurrent.CompletableFuture;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.TimeoutException;
import java.util.concurrent.atomic.AtomicInteger;

public class Main {
    static final AtomicInteger running = new AtomicInteger();

    static String search(String query) {
        running.incrementAndGet();
        try {
            Thread.sleep(200); // a slow backend
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
        running.decrementAndGet();
        return "results for " + query;
    }

    static String searchWithTimeout(String query, long limitMs) throws Exception {
        try {
            return CompletableFuture.supplyAsync(() -> search(query)).get(limitMs, TimeUnit.MILLISECONDS);
        } catch (TimeoutException e) {
            return "search timed out";
        }
    }

    public static void main(String[] args) throws Exception {
        for (String q : new String[] {"go", "select", "timeout"}) {
            System.out.println(q + ": " + searchWithTimeout(q, 50));
        }
        Thread.sleep(1000); // long after every search has finished
        System.out.println("searches still running a second later: " + running.get());
    }
}
