import java.util.List;

public class Main {
    public static void main(String[] args) {
        for (int i = 0; i < 3; i++) {
            System.out.print(i + " ");
        }
        System.out.println();

        int n = 1;
        while (n < 100) {
            n *= 3;
        }
        System.out.println("n: " + n);

        List<String> words = List.of("go", "is", "fun");
        for (int i = 0; i < words.size(); i++) {
            System.out.println(i + " " + words.get(i));
        }

        int size = "gopher".length();
        if (size > 5) {
            System.out.println("long word: " + size);
        }

        for (String day : List.of("sat", "mon")) {
            switch (day) { // the arrow form never falls through
                case "sat", "sun" -> System.out.println(day + " weekend");
                default -> System.out.println(day + " weekday");
            }
        }
    }
}
