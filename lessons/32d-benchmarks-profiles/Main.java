import java.util.function.ToIntFunction;

// The JDK has no benchmark runner; JMH (from the OpenJDK project) is the standard library
// for it. A warmed-up, timed loop stands in here.
public class Main {
    static final String TEXT = "the quick brown fox jumps over the lazy dog\n".repeat(100);

    static int countFields(String s) {
        String t = s.strip();
        return t.isEmpty() ? 0 : t.split("\\s+").length;
    }

    static int countWords(String s) {
        int n = 0;
        boolean inWord = false;
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            boolean space = c == ' ' || c == '\n' || c == '\t';
            if (!space && !inWord) n++;
            inWord = !space;
        }
        return n;
    }

    static void time(String name, ToIntFunction<String> f) {
        int runs = 20000;
        long sink = 0;
        for (int i = 0; i < runs; i++) sink += f.applyAsInt(TEXT); // warm-up for the JIT
        long start = System.nanoTime();
        for (int i = 0; i < runs; i++) sink += f.applyAsInt(TEXT);
        long ns = (System.nanoTime() - start) / runs;
        System.out.println(name + ": " + ns + " ns per call (" + runs + " runs, sink " + sink + ")");
    }

    public static void main(String[] args) {
        time("countFields", Main::countFields);
        time("countWords", Main::countWords);
    }
}
