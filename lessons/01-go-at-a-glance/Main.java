import java.util.List;

public class Main {
    static String greet(String name) {
        return "Hello, " + name + "!";
    }

    // Java has no multiple return values; a record holds the two.
    record QuotRem(int q, int r) {}

    static QuotRem divide(int a, int b) {
        return new QuotRem(a / b, a % b);
    }

    public static void main(String[] args) {
        System.out.println(greet("Ada"));

        int total = 0;
        for (int n = 1; n <= 4; n++) {
            total += n;
        }
        System.out.println("total: " + total);

        QuotRem d = divide(17, 5);
        System.out.printf("17 / 5 = %d remainder %d%n", d.q(), d.r());

        List<String> names = List.of("Ada", "Grace");
        for (int i = 0; i < names.size(); i++) {
            if (i > 0) {
                System.out.println("then " + names.get(i));
            } else {
                System.out.println("first " + names.get(i));
            }
        }
    }
}
