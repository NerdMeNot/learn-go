import java.util.concurrent.SynchronousQueue;

public class Main {
    static String query(String replica) {
        return "result from " + replica;
    }

    // SynchronousQueue is Java's unbuffered channel: put waits for a take.
    static String first(String[] replicas) throws InterruptedException {
        var ch = new SynchronousQueue<String>();
        for (String r : replicas) {
            new Thread(() -> {
                try {
                    ch.put(query(r));
                } catch (InterruptedException e) {
                    return;
                }
            }).start();
        }
        return ch.take();
    }

    public static void main(String[] args) throws InterruptedException {
        System.out.println("threads before: " + Thread.activeCount());
        for (int i = 0; i < 5; i++) first(new String[] {"a", "b", "c"});
        Thread.sleep(50);
        System.out.println("threads after: " + Thread.activeCount());
        // main returns here, but the JVM waits for the blocked threads.
    }
}
