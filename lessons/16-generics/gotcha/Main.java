import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.List;

public class Main {
    public static void main(String[] args) {
        // Java's standard library has no JSON parser; the same values, built by hand.
        List<Object> tags = List.of("go", "web", "go", List.of("a", "b"));
        System.out.println("tags: " + tags.size());
        System.out.println("unique: " + new ArrayList<>(new LinkedHashSet<>(tags)));
    }
}
