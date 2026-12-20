import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

public class Main {
    static class Visits {
        private final Map<String, Integer> byPage = new HashMap<>();

        synchronized void record(String page) { // the object's own lock
            byPage.merge(page, 1, Integer::sum);
        }

        synchronized int count(String page) {
            return byPage.getOrDefault(page, 0);
        }
    }

    public static void main(String[] args) throws InterruptedException {
        var visits = new Visits();
        List<Thread> threads = new ArrayList<>();
        for (int t = 0; t < 4; t++) {
            threads.add(Thread.ofPlatform().start(() -> {
                for (int i = 0; i < 1000; i++) {
                    visits.record("/home");
                    if (i % 2 == 0) visits.record("/about");
                }
            }));
        }
        for (Thread t : threads) t.join();
        System.out.println("/home: " + visits.count("/home"));
        System.out.println("/about: " + visits.count("/about"));
    }
}
