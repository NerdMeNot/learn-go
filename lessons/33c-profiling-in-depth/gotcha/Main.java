import java.nio.file.Files;
import java.nio.file.Path;
import jdk.jfr.Configuration;
import jdk.jfr.Recording;
import jdk.jfr.consumer.RecordingFile;

// JFR's default settings record jdk.JavaMonitorEnter, a thread waiting to enter a
// synchronized block, for any wait over 20 ms. Nothing else needs switching on.
public class Main {
    static final Object lock = new Object();

    public static void main(String[] args) throws Exception {
        Path file = Files.createTempFile("locks", ".jfr");
        try (Recording r = new Recording(Configuration.getConfiguration("default"))) {
            r.start();
            Thread other;
            synchronized (lock) {
                other = Thread.ofPlatform().start(() -> { synchronized (lock) { } }); // waits for us
                Thread.sleep(50);
            }
            other.join();
            r.stop();
            r.dump(file);
        }
        long waits = RecordingFile.readAllEvents(file).stream()
                .filter(e -> e.getEventType().getName().equals("jdk.JavaMonitorEnter")).count();
        System.out.println("lock waits recorded: " + (waits > 0 ? "yes" : "no"));
    }
}
