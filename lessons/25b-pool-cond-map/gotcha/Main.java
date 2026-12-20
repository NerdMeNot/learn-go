import java.util.ArrayDeque;

public class Main {
    static final ArrayDeque<StringBuilder> pool = new ArrayDeque<>(); // spare buffers

    static String greeting(String name) {
        StringBuilder buf = pool.isEmpty() ? new StringBuilder() : pool.pop();
        buf.setLength(0);
        buf.append("hello, ").append(name);
        pool.push(buf);        // back in the pool...
        return buf.toString(); // ...and toString, which copies the characters
    }

    public static void main(String[] args) {
        String first = greeting("ana");
        String second = greeting("bo");
        System.out.println(first);
        System.out.println(second);
    }
}
