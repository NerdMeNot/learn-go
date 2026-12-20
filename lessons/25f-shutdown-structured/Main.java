import java.util.concurrent.*;

public class Main {
    public static void main(String[] args) throws Exception {
        BlockingQueue<Integer> jobs = new LinkedBlockingQueue<>();
        CountDownLatch stopping = new CountDownLatch(1);
        Thread worker = new Thread(() -> { // finishes the job in hand, then stops
            try {
                for (;;) {
                    Integer n = jobs.poll(10, TimeUnit.MILLISECONDS);
                    if (n == null) {
                        if (stopping.getCount() == 0) { System.out.println("worker: stopping"); return; }
                        continue;
                    }
                    Thread.sleep(50); // the job
                    System.out.println("worker: finished job " + n);
                }
            } catch (InterruptedException e) { }
        });
        worker.start();

        // Java has no supported signal handler; a shutdown hook runs on SIGTERM, and the JVM
        // exits when the hooks are done (with status 143). halt(0) reports a clean exit instead.
        Runtime.getRuntime().addShutdownHook(new Thread(() -> {
            stopping.countDown();
            try { worker.join(); } catch (InterruptedException e) { }
            System.out.println("main: clean exit");
            Runtime.getRuntime().halt(0);
        }));

        for (int n = 1; n <= 3; n++) jobs.put(n);
        long pid = ProcessHandle.current().pid();
        new ProcessBuilder("sh", "-c", "kill -TERM " + pid).start().waitFor(); // what Kubernetes would do
        Thread.sleep(10_000); // main is still busy when the signal arrives
    }
}
