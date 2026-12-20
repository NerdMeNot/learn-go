import java.time.LocalDateTime;
import java.time.format.DateTimeFormatter;

public class Main {
    // hh is the 12-hour clock; HH is the 24-hour one.
    static final DateTimeFormatter STAMP = DateTimeFormatter.ofPattern("yyyy-MM-dd hh:mm:ss");

    public static void main(String[] args) {
        LocalDateTime opened = LocalDateTime.of(2026, 11, 28, 9, 15);
        LocalDateTime closed = LocalDateTime.of(2026, 11, 28, 15, 30);
        System.out.println("opened: " + opened.format(STAMP));
        System.out.println("closed: " + closed.format(STAMP));
    }
}
