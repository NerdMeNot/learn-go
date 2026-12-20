public class Main {
    // Java has no structs: these are objects, laid out by the JVM, not by you.
    static class Loose { boolean active; long id; boolean admin; }
    static class Tight { long id; boolean active; boolean admin; }

    static long bytesPerObject(Runnable makeMany) {
        var bean = (com.sun.management.ThreadMXBean) java.lang.management.ManagementFactory.getThreadMXBean();
        long id = Thread.currentThread().threadId();
        long before = bean.getThreadAllocatedBytes(id);
        makeMany.run();
        return (bean.getThreadAllocatedBytes(id) - before) / 100_000;
    }

    static Object[] keep = new Object[100_000];

    public static void main(String[] args) {
        long loose = bytesPerObject(() -> { for (int i = 0; i < keep.length; i++) keep[i] = new Loose(); });
        long tight = bytesPerObject(() -> { for (int i = 0; i < keep.length; i++) keep[i] = new Tight(); });
        System.out.println("Loose: " + loose + " bytes per object");
        System.out.println("Tight: " + tight + " bytes per object");
        System.out.println("same size, whatever the field order: " + (loose == tight));
    }
}
