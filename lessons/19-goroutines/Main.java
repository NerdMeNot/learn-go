import java.util.List;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;

public class Main {
    // Stands in for slow work, such as fetching a page.
    static int wordCount(String text) throws InterruptedException {
        Thread.sleep(50);
        return text.split("\\s+").length;
    }

    public static void main(String[] args) throws Exception {
        List<String> pages = List.of("go is fun", "goroutines are cheap", "a channel connects goroutines");
        List<Integer> counts;
        // One virtual thread per task; closing the executor waits for every task.
        try (var pool = Executors.newVirtualThreadPerTaskExecutor()) {
            List<Future<Integer>> futures = pages.stream()
                    .map(page -> pool.submit(() -> wordCount(page)))
                    .toList();
            counts = futures.stream().map(f -> {
                try {
                    return f.get();
                } catch (Exception e) {
                    throw new RuntimeException(e);
                }
            }).toList();
        }
        for (int i = 0; i < counts.size(); i++) {
            System.out.println("page " + i + ": " + counts.get(i) + " words");
        }
    }
}
