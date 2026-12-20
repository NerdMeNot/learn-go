import java.util.ArrayList;
import java.util.List;
import java.util.Optional;

public class Main {
    static <T extends Comparable<T>> T largest(List<T> xs) {
        T best = xs.get(0);
        for (T x : xs.subList(1, xs.size())) {
            if (x.compareTo(best) > 0) best = x;
        }
        return best;
    }

    static class Stack<T> {
        private final List<T> items = new ArrayList<>();
        void push(T x) { items.add(x); }
        Optional<T> pop() {
            return items.isEmpty() ? Optional.empty() : Optional.of(items.removeLast());
        }
    }

    public static void main(String[] args) {
        System.out.println("largest int: " + largest(List.of(3, 9, 4)));
        System.out.println("largest string: " + largest(List.of("pear", "apple", "fig")));

        Stack<String> s = new Stack<>();
        s.push("a");
        s.push("b");
        System.out.println("pop: " + s.pop());
        s.pop();
        System.out.println("pop on empty: " + s.pop());
    }
}
