import java.util.concurrent.BlockingQueue;
import java.util.concurrent.SynchronousQueue;

public class Main {
    static String check(String name) {
        return name + ": ok";
    }

    public static void main(String[] args) throws InterruptedException {
        // SynchronousQueue is the JDK's unbuffered channel: put waits for a take.
        BlockingQueue<String> results = new SynchronousQueue<>();
        for (String name : new String[] {"ana", "ben"}) {
            results.put(check(name)); // queue the result for later
        }
        while (!results.isEmpty()) {
            System.out.println(results.take());
        }
    }
}
