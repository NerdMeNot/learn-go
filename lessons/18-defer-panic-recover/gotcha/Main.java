import java.util.List;

public class Main {
    static void process(List<String> items) {
        int count = 0;
        try {
            for (String item : items) {
                System.out.println("item: " + item);
                count++;
            }
        } finally {
            System.out.println("processed " + count + " items");
        }
    }

    public static void main(String[] args) {
        process(List.of("a", "b", "c"));
    }
}
