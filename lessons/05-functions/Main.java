import java.util.function.Function;
import java.util.function.IntSupplier;

public class Main {
    record DivMod(int q, int r) {} // Java returns one value: wrap two in a record

    static DivMod divmod(int a, int b) {
        return new DivMod(a / b, a % b);
    }

    static int sum(int... nums) {
        int total = 0;
        for (int n : nums) total += n;
        return total;
    }

    static IntSupplier counter() {
        int[] count = {0}; // a lambda can only capture effectively final locals
        return () -> ++count[0];
    }

    public static void main(String[] args) {
        DivMod d = divmod(17, 5);
        System.out.println("17 / 5: " + d.q() + " remainder " + d.r());

        System.out.println("sum: " + sum(1, 2, 3) + " " + sum());
        int[] nums = {4, 5, 6};
        System.out.println("sum of a slice: " + sum(nums));

        Function<String, String> shout = String::toUpperCase; // a function is a value
        System.out.println("shout: " + shout.apply("go"));

        IntSupplier next = counter();
        next.getAsInt();
        next.getAsInt();
        System.out.println("count: " + next.getAsInt());
    }
}
