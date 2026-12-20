import java.nio.charset.StandardCharsets;

public class Main {
    public static void main(String[] args) {
        String s = "héllo, 世界";
        System.out.println("bytes: " + s.getBytes(StandardCharsets.UTF_8).length);
        System.out.println("characters: " + s.codePointCount(0, s.length()));
        System.out.println("upper: " + s.toUpperCase());
        System.out.println("has 世界: " + s.contains("世界"));

        String t = "hé世";
        for (int i = 0; i < t.length(); i = t.offsetByCodePoints(i, 1)) { // i counts UTF-16 units
            System.out.println("at " + i + ": " + Character.toString(t.codePointAt(i)));
        }

        StringBuilder b = new StringBuilder();
        for (int n = 0; n < 3; n++) b.append(n).append(';');
        System.out.println("built: " + b);
    }
}
