import java.util.concurrent.BlockingQueue;
import java.util.concurrent.SynchronousQueue;

public class Main {
    static final String DONE = new String("DONE"); // a sentinel: queues cannot be closed

    static void produce(String text, BlockingQueue<String> out) {
        try {
            for (String w : text.split(" ")) {
                out.put(w); // waits until main takes it, like an unbuffered channel
            }
            out.put(DONE);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
    }

    public static void main(String[] args) throws InterruptedException {
        BlockingQueue<String> words = new SynchronousQueue<>();
        Thread.startVirtualThread(() -> produce("share memory by communicating", words));

        for (String w = words.take(); w != DONE; w = words.take()) {
            System.out.println("got: " + w);
        }
        System.out.println("after the sentinel: poll() = " + words.poll());
    }
}
