import java.util.ArrayList;
import java.util.List;

public class Main {
    interface Setter {
        void set(String s);
    }

    static class Celsius implements Setter {
        double value;

        public void set(String s) {
            value = Double.parseDouble(s);
        }
    }

    // Type arguments are erased, so the method has no class to construct.
    static <T extends Setter> List<T> parseAll(List<String> xs) {
        List<T> out = new ArrayList<>();
        for (String s : xs) {
            T t = new T();
            t.set(s);
            out.add(t);
        }
        return out;
    }

    public static void main(String[] args) {
        System.out.println(Main.<Celsius>parseAll(List.of("21.5", "19")).size());
    }
}
