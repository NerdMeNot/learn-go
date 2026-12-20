import java.util.ArrayList;
import java.util.List;

public class Main {
    static List<String> words(String s) {
        List<String> out = new ArrayList<>();
        for (String w : s.trim().split("\\s+")) if (!w.isEmpty()) out.add(w.toLowerCase());
        return out;
    }

    public static void main(String[] args) {
        Object[][] cases = {{"Go Test", List.of("go", "test")}, {"", List.of()}};
        for (Object[] c : cases) {
            List<String> got = words((String) c[0]);
            System.out.println("words(\"" + c[0] + "\") = " + got + ", want " + c[1] + ": same? " + got.equals(c[1]));
        }
    }
}
