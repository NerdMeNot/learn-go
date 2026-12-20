import java.nio.file.Files;
import java.nio.file.Path;

public class Main {
    static long rssMB() throws Exception {
        return Long.parseLong(Files.readString(Path.of("/proc/self/statm")).split(" ")[1]) * 4096 >> 20;
    }

    static String size(long mb) { return mb < 50 ? "under 50 MB" : "150 MB or more"; }

    static byte[][] cache;

    public static void main(String[] args) throws Exception {
        cache = new byte[200_000][];
        for (int i = 0; i < cache.length; i++) {
            cache[i] = new byte[1024];
            java.util.Arrays.fill(cache[i], (byte) i);  // a 200 MB spike
        }
        System.out.println("during the spike, RSS: " + size(rssMB()));
        cache = null;
        System.gc(); // a full collection with G1, the default collector
        System.out.println("after dropping it, RSS: " + size(rssMB()));
        System.out.println("heap the JVM has committed: " + size(Runtime.getRuntime().totalMemory() >> 20));
    }
}
