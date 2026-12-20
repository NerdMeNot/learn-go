import java.util.List;

public class Main {
    record Parsed(int n, Exception err) {}

    static Parsed atoi(String s) {
        try {
            return new Parsed(Integer.parseInt(s), null);
        } catch (NumberFormatException e) {
            return new Parsed(0, e);
        }
    }

    static Parsed sum(List<String> fields) {
        int total = 0;
        Exception err = null;
        for (String f : fields) {
            Parsed p = atoi(f);
            int n = p.n();
            Exception err = p.err(); // a second err inside the loop
            if (err != null) {
                break;
            }
            total += n;
        }
        return new Parsed(total, err);
    }

    public static void main(String[] args) {
        Parsed r = sum(List.of("10", "20", "x", "5"));
        System.out.println("total: " + r.n());
        System.out.println("err: " + r.err());
    }
}
