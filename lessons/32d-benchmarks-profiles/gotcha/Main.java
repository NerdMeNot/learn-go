import java.lang.management.ManagementFactory;

// The same measurement in Java: allocate a Point per call and throw it away, after the JIT
// has compiled the loop. HotSpot's escape analysis can remove an allocation that never escapes.
public class Main {
    record Point(int x, int y) {}

    static Point newPoint(int x, int y) { return new Point(x, y); }

    static long allocated() {
        return ((com.sun.management.ThreadMXBean) ManagementFactory.getThreadMXBean()).getCurrentThreadAllocatedBytes();
    }

    static long loop(int n) {
        long sum = 0;
        for (int i = 0; i < n; i++) sum += newPoint(i, 2).x();
        return sum;
    }

    public static void main(String[] args) {
        for (int i = 0; i < 20; i++) loop(1_000_000); // let the JIT compile it
        long before = allocated();
        loop(1_000_000);
        long perCall = Math.round((allocated() - before) / 1_000_000.0);
        System.out.println("bytes allocated per newPoint, rounded: " + perCall);
    }
}
