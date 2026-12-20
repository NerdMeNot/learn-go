import java.nio.file.Files;
import java.nio.file.Path;
import java.util.HashMap;
import java.util.Map;
import jdk.jfr.Configuration;
import jdk.jfr.Recording;
import jdk.jfr.consumer.RecordedEvent;
import jdk.jfr.consumer.RecordingFile;

// JDK Flight Recorder ships with the JDK. Its "profile" settings sample every thread's stack
// as jdk.ExecutionSample events; the program records itself and reads the file back.
public class Main {
    static boolean isPrime(int n) {
        for (int d = 2; d * d <= n; d++) if (n % d == 0) return false;
        return n >= 2;
    }

    static int countPrimes(int limit) {
        int count = 0;
        for (int n = 0; n < limit; n++) if (isPrime(n)) count++;
        return count;
    }

    public static void main(String[] args) throws Exception {
        Path file = Files.createTempFile("cpu", ".jfr");
        int primes;
        try (Recording r = new Recording(Configuration.getConfiguration("profile"))) {
            r.start();
            primes = countPrimes(12_000_000);
            r.stop();
            r.dump(file);
        }
        System.out.println("primes below 12,000,000: " + primes);

        Map<String, Integer> top = new HashMap<>(); // samples per top-of-stack method
        int total = 0;
        for (RecordedEvent e : RecordingFile.readAllEvents(file)) {
            if (!e.getEventType().getName().equals("jdk.ExecutionSample") || e.getStackTrace() == null) continue;
            String name = e.getStackTrace().getFrames().get(0).getMethod().getName();
            top.merge(name, 1, Integer::sum);
            total++;
        }
        var hottest = top.entrySet().stream().max(Map.Entry.comparingByValue()).orElseThrow();
        System.out.println("hottest function: " + hottest.getKey());
        System.out.println("more than 80% of the samples: " + (hottest.getValue() > 0.8 * total));
    }
}
