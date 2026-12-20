import java.io.BufferedReader;
import java.io.InputStreamReader;

// HotSpot inlines while the program runs, once a method is hot. -XX:+PrintInlining (a
// diagnostic flag) prints each decision; a child JVM runs with it.
public class Main {
    record Point(int x, int y) {}

    static Point newPoint(int x, int y) {
        return new Point(x, y);
    }

    static long loop(int n) {
        long sum = 0;
        for (int i = 0; i < n; i++) {
            Point p = newPoint(i, 2);
            sum += p.x() + p.y();
        }
        return sum;
    }

    public static void main(String[] args) throws Exception {
        if (args.length > 0) {
            long total = 0;
            for (int i = 0; i < 200; i++) total += loop(100_000); // hot, so the JIT compiles it
            System.out.println(total);
            return;
        }
        Process child = new ProcessBuilder("java", "-XX:+UnlockDiagnosticVMOptions", "-XX:+PrintInlining",
                "-cp", System.getProperty("java.class.path"), "Main", "child").redirectErrorStream(true).start();
        boolean inlined = false;
        try (BufferedReader r = new BufferedReader(new InputStreamReader(child.getInputStream()))) {
            for (String line; (line = r.readLine()) != null; ) {
                if (line.contains("Main::newPoint") && line.contains("inline (hot)")) inlined = true;
            }
        }
        child.waitFor();
        System.out.println("HotSpot inlined newPoint: " + inlined);
    }
}
