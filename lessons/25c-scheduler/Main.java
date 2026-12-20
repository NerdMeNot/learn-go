import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.concurrent.CountDownLatch;

public class Main {
    static String osThreads() throws Exception {
        for (String l : Files.readAllLines(Path.of("/proc/self/status")))
            if (l.startsWith("Threads:")) return l.split("\\s+")[1];
        return "?";
    }

    public static void main(String[] args) throws Exception {
        int tasks = 1000;
        long start = System.nanoTime();
        var asleep = new CountDownLatch(tasks);
        var threads = new ArrayList<Thread>();
        for (int i = 0; i < tasks; i++) {
            threads.add(Thread.ofVirtual().start(() -> {
                asleep.countDown();
                try { Thread.sleep(1000); } catch (InterruptedException e) { }
            }));
        }
        asleep.await();
        System.out.println("virtual threads asleep: " + tasks);
        System.out.println("OS threads: " + osThreads());
        for (Thread t : threads) t.join();
        System.out.println("all done in under 2s: " + ((System.nanoTime() - start) < 2_000_000_000L));
    }
}
