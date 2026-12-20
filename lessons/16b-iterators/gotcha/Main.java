import java.util.function.IntPredicate;

public class Main {
    record Tree(int val, Tree left, Tree right) {
        Tree(int val) { this(val, null, null); }

        // Push style, like Go: the callback returns false to stop.
        void walk(IntPredicate visit) {
            if (left != null) left.walk(visit);
            if (!visit.test(val)) return; // checked here...
            if (right != null) right.walk(visit);
        }
    }

    static int calls = 0;

    public static void main(String[] args) {
        Tree tree = new Tree(4, new Tree(2, new Tree(1), new Tree(3)), new Tree(6, new Tree(5), new Tree(7)));
        tree.walk(v -> {
            calls++;
            if (v > 2) return false; // "break"
            System.out.println("v: " + v);
            return true;
        });
        System.out.println("done, visitor called " + calls + " times");
    }
}
