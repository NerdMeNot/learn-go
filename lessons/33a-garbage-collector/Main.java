import java.lang.management.ManagementFactory;

public class Main {
    static byte[] sink;

    public static void main(String[] args) {
        for (int i = 0; i < 400_000; i++) sink = new byte[1024]; // 400 MB of short-lived garbage
        for (var gc : ManagementFactory.getGarbageCollectorMXBeans()) {
            System.out.println(gc.getName() + ", ran: " + (gc.getCollectionCount() > 0));
        }
    }
}
