import java.nio.charset.StandardCharsets;
import java.util.Arrays;

public class Main {
    static String describe(Object v) {
        return switch (v) { // pattern matching for switch (Java 21)
            case null -> "nothing";
            case Integer n -> "int " + n + ", doubled " + n * 2;
            case String s -> "string \"" + s + "\", " + s.getBytes(StandardCharsets.UTF_8).length + " bytes";
            case int[] a -> "slice of " + a.length + " ints";
            default -> "something else: " + v;
        };
    }

    public static void main(String[] args) {
        for (Object v : Arrays.asList(42, "héllo", new int[] {1, 2, 3}, null, 2.5)) {
            System.out.println(describe(v));
        }

        Object v = "hi";
        System.out.println("string? " + (v instanceof String s ? s : "") + " " + (v instanceof String));
        System.out.println("int? " + (v instanceof Integer n ? n : 0) + " " + (v instanceof Integer));
    }
}
