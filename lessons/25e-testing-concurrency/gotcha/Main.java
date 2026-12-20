import java.util.concurrent.LinkedBlockingQueue;

public class Main {
    public static void main(String[] args) {
        // A leak check: start a watcher, interrupt it, see whether it is still alive.
        var events = new LinkedBlockingQueue<String>();
        Thread watcher = Thread.ofVirtual().start(() -> {
            try {
                while (true) events.take();
            } catch (InterruptedException e) {
                // stop
            }
        });
        watcher.interrupt(); // the watcher returns: nothing leaks
        System.out.println("leaked threads: " + (watcher.isAlive() ? 1 : 0));
    }
}
