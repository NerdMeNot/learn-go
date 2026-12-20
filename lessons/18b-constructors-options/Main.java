import java.time.Duration;

public class Main {
    static class Server {
        final String addr;
        final Duration timeout;

        // No default arguments in Java: an overload supplies the default.
        Server(String addr) { this(addr, Duration.ofSeconds(30)); }

        Server(String addr, Duration timeout) {
            if (addr.isEmpty()) throw new IllegalArgumentException("server: empty address");
            this.addr = addr;
            this.timeout = timeout;
        }
    }

    public static void main(String[] args) {
        Server s = new Server("localhost:8080");
        System.out.println("server: " + s.addr + " " + s.timeout.toSeconds() + "s");

        try {
            new Server("", Duration.ofSeconds(5));
        } catch (IllegalArgumentException e) {
            System.out.println("error: " + e.getMessage());
        }

        StringBuilder b = new StringBuilder(); // every object comes from a constructor
        b.append("made by a constructor, ");
        b.append("ready");
        System.out.println(b);
    }
}
