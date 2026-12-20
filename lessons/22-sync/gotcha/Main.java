import java.util.ArrayList;
import java.util.List;

public class Main {
    static class Counter {
        int n;

        synchronized void inc() { // `this` is the object itself, never a copy
            n++;
        }
    }

    public static void main(String[] args) throws InterruptedException {
        var c = new Counter();
        List<Thread> threads = new ArrayList<>();
        for (int t = 0; t < 4; t++) {
            threads.add(Thread.ofPlatform().start(() -> {
                for (int i = 0; i < 250; i++) c.inc();
            }));
        }
        for (Thread t : threads) t.join();
        System.out.println("count: " + c.n);
    }
}
