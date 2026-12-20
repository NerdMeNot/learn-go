import java.util.List;
import java.util.stream.Collectors;
import java.util.stream.Stream;

public class Main {
    // A stream of pairs (a, b), mapped to a: lazy and endless.
    static Stream<Long> fib() {
        return Stream.iterate(new long[] {0, 1}, p -> new long[] {p[1], p[0] + p[1]}).map(p -> p[0]);
    }

    public static void main(String[] args) {
        List<Long> small = fib().takeWhile(n -> n <= 50).collect(Collectors.toList());
        System.out.println("under 50: " + small);

        List<String> steps = List.of("mix", "bake", "eat");
        for (int i = steps.size() - 1; i >= 0; i--) {
            System.out.println("undo " + i + " " + steps.get(i));
        }
    }
}
