import java.lang.management.ManagementFactory;
import java.util.logging.Level;
import java.util.logging.Logger;

public class Main {
    public static void main(String[] args) {
        Logger log = Logger.getLogger("shop"); // INFO and above: debug (FINE) is off
        var bean = (com.sun.management.ThreadMXBean) ManagementFactory.getThreadMXBean();
        long thread = Thread.currentThread().threadId();
        int[] orders = new int[1000];
        for (int i = 0; i < orders.length; i++) orders[i] = 1000 + i;

        long before = bean.getThreadAllocatedBytes(thread);
        for (int id : orders) log.log(Level.FINE, "processing order {0}", id); // id is boxed to an Integer
        long perOrder = (bean.getThreadAllocatedBytes(thread) - before) / orders.length;
        System.out.println("boxed argument, 16 bytes or more per order: " + (perOrder >= 16));

        before = bean.getThreadAllocatedBytes(thread);
        for (int id : orders) log.fine(() -> "processing order " + id); // a Supplier that captures id
        perOrder = (bean.getThreadAllocatedBytes(thread) - before) / orders.length;
        System.out.println("supplier, 16 bytes or more per order:       " + (perOrder >= 16));

        before = bean.getThreadAllocatedBytes(thread);
        for (int id : orders) {
            if (log.isLoggable(Level.FINE)) log.log(Level.FINE, "processing order {0}", id);
        }
        perOrder = (bean.getThreadAllocatedBytes(thread) - before) / orders.length;
        System.out.println("isLoggable first, 16 bytes or more per order: " + (perOrder >= 16));
    }
}
