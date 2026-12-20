import java.util.concurrent.CompletableFuture;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.TimeoutException;

public class Main {
    static CompletableFuture<String> fetch(String mirror, long delayMs) {
        return CompletableFuture.supplyAsync(() -> mirror,
                CompletableFuture.delayedExecutor(delayMs, TimeUnit.MILLISECONDS));
    }

    public static void main(String[] args) throws Exception {
        var a = fetch("mirror-a", 300);
        var b = fetch("mirror-b", 30);
        try {
            System.out.println("first answer: " + CompletableFuture.anyOf(a, b).get(150, TimeUnit.MILLISECONDS));
        } catch (TimeoutException e) {
            System.out.println("no answer in 150ms");
        }

        var c = fetch("mirror-c", 500);
        try {
            System.out.println("answer: " + c.get(150, TimeUnit.MILLISECONDS));
        } catch (TimeoutException e) {
            System.out.println("mirror-c: no answer in 150ms");
        }
    }
}
