import java.lang.management.ManagementFactory;

public class Main {
    record Point(int x, int y) {}

    static Point newPoint(int x, int y) { return new Point(x, y); }

    static Point kept;  // outlives every call
    static int n = 7;

    // Bytes this thread allocated while running the task `calls` times.
    static long bytesPerCall(Runnable task, int calls) {
        var bean = (com.sun.management.ThreadMXBean) ManagementFactory.getThreadMXBean();
        long id = Thread.currentThread().threadId();
        long before = bean.getThreadAllocatedBytes(id);
        for (int i = 0; i < calls; i++) task.run();
        return (bean.getThreadAllocatedBytes(id) - before) / calls;
    }

    public static void main(String[] args) {
        Runnable used = () -> { Point p = newPoint(n, n); n = p.x() + p.y() - n; };
        Runnable stored = () -> { kept = newPoint(n, n); };
        System.out.println("bytes allocated per call:");
        System.out.println("  first 1,000 calls, used and dropped, 24 or more: " + (bytesPerCall(used, 1_000) >= 24));
        bytesPerCall(used, 10_000_000);   // give the JIT time to compile the loop
        bytesPerCall(stored, 10_000_000);
        System.out.println("  after JIT, used and dropped, under 1: " + (bytesPerCall(used, 10_000_000) < 1));
        System.out.println("  after JIT, stored in a field:         " + bytesPerCall(stored, 10_000_000));
    }
}
