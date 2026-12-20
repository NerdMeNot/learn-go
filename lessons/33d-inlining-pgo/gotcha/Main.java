import java.lang.management.ManagementFactory;

// The same constructor with its bookkeeping in a finally block. HotSpot's JIT still
// inlines it once it is hot, and escape analysis removes the Point.
public class Main {
    record Point(int x, int y) {}

    static int made;

    static Point newPoint(int x, int y) {
        try {
            return new Point(x, y);
        } finally {
            made++;
        }
    }

    static long loop(int n) {
        long sum = 0;
        for (int i = 0; i < n; i++) {
            Point p = newPoint(i, 2);
            sum += p.x() + p.y();
        }
        return sum;
    }

    public static void main(String[] args) {
        var bean = (com.sun.management.ThreadMXBean) ManagementFactory.getThreadMXBean();
        long sink = 0;
        for (int i = 0; i < 200; i++) sink += loop(100_000); // warm up the JIT
        long before = bean.getCurrentThreadAllocatedBytes();
        sink += loop(1_000_000);
        long perCall = (bean.getCurrentThreadAllocatedBytes() - before) / 1_000_000;
        System.out.println("bytes allocated per newPoint after warm-up: " + perCall + " (sink " + (sink > 0) + ")");
    }
}
