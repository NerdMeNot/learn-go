import java.util.concurrent.*;

public class Main {
    public static void main(String[] args) throws Exception {
        BlockingQueue<Integer> jobs = new LinkedBlockingQueue<>();
        BlockingQueue<Integer> results = new LinkedBlockingQueue<>(); // no capacity: put never waits
        for (int n = 1; n <= 10; n++) jobs.put(n);
        Thread[] workers = new Thread[3];
        for (int k = 0; k < 3; k++) {
            workers[k] = new Thread(() -> {
                Integer n;
                while ((n = jobs.poll()) != null) results.add(n * n);
            });
            workers[k].start();
        }
        for (Thread w : workers) w.join(); // wait for the workers to finish...
        int sum = 0;
        for (int sq : results) sum += sq; // ...then add up what they sent
        System.out.println("sum of squares: " + sum);
    }
}
