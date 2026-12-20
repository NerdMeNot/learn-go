import java.util.Arrays;
import java.util.stream.Collectors;

// Java has no test runner in the JDK (JUnit is the usual one); plain checks stand in here.
public class Main {
    static String slug(String title) {
        return Arrays.stream(title.toLowerCase().split("[^\\p{L}\\p{N}]+"))
            .filter(w -> !w.isEmpty())
            .collect(Collectors.joining("-"));
    }

    public static void main(String[] args) {
        String[][] cases = {
            {"simple", "Hello, World!", "hello-world"},
            {"extra spaces", "  Go   testing  ", "go-testing"},
            {"accents", "Café Crème", "café-crème"},
            {"empty", "", ""},
        };
        for (String[] c : cases) {
            String got = slug(c[1]);
            if (!got.equals(c[2])) throw new AssertionError(c[0] + ": got " + got + ", want " + c[2]);
            System.out.println("ok: " + c[0]);
        }
    }
}
