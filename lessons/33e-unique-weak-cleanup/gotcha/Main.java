import java.lang.ref.Cleaner;
import java.util.HashMap;
import java.util.Map;
import java.util.concurrent.atomic.AtomicInteger;

public class Main {
    record Handle(String name) {}

    static final Map<String, Handle> registry = new HashMap<>(); // every open handle
    static final Cleaner cleaner = Cleaner.create();
    static final AtomicInteger cleaned = new AtomicInteger();

    static Handle open(String name) {
        Handle h = new Handle(name);
        registry.put(name, h);
        cleaner.register(h, cleaned::incrementAndGet); // runs when h is unreachable
        return h;
    }

    public static void main(String[] args) throws Exception {
        for (String name : new String[] {"a", "b", "c"}) open(name); // used and dropped at once
        for (int i = 0; i < 5 && cleaned.get() < 3; i++) {
            System.gc();
            Thread.sleep(20);
        }
        System.out.println("handles cleaned up: " + cleaned.get() + " of 3");
        System.out.println("still in the registry: " + registry.size());
    }
}
