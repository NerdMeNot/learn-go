import java.time.Duration;
import java.time.LocalDate;
import java.time.ZoneOffset;
import java.time.ZonedDateTime;
import java.time.format.DateTimeFormatter;

public class Main {
    public static void main(String[] args) {
        ZonedDateTime start = ZonedDateTime.of(2026, 11, 28, 15, 30, 0, 0, ZoneOffset.UTC);
        Duration timeout = Duration.ofSeconds(90);
        System.out.println("timeout: " + timeout);

        ZonedDateTime end = start.plus(timeout);
        System.out.println("end: " + end.format(DateTimeFormatter.ofPattern("yyyy-MM-dd HH:mm:ss")));
        System.out.println("RFC 3339: " + end.format(DateTimeFormatter.ISO_OFFSET_DATE_TIME));

        ZonedDateTime xmas = LocalDate.parse("2026-12-25").atStartOfDay(ZoneOffset.UTC);
        System.out.println("until Christmas: " + Duration.between(start, xmas));
        System.out.println("before? " + start.isBefore(xmas));
    }
}
