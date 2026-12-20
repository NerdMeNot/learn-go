public class Main {
    static long counter = 0;

    public static void main(String[] args) throws InterruptedException {
        // One carrier thread for every virtual thread: Java's nearest thing to GOMAXPROCS(1).
        System.setProperty("jdk.virtualThreadScheduler.parallelism", "1");
        Runnable work = () -> {
            for (int i = 0; i < 100_000_000; i++) counter++;
        };
        Thread a = Thread.ofVirtual().start(work);
        Thread b = Thread.ofVirtual().start(work);
        a.join();
        b.join();
        System.out.println("counter: " + counter);
    }
}
