import java.util.Arrays;

public class Main {
    record Point(int x, int y) {}

    public static void main(String[] args) {
        var p = new Point(3, 4);
        System.out.println(p + " " + p.getClass().getSimpleName());
        System.out.printf("[%5.1f] [%-5s] [%05d] \"%s\"%n", 3.14159, "go", 42, "hi");

        String[] parts = Arrays.stream("ana, 30 ,  Lisbon".split(",")).map(String::strip).toArray(String[]::new);
        System.out.println(parts.length + " " + String.join("|", parts));

        int age = Integer.parseInt(parts[1]);
        System.out.println("age: " + (age + 1) + " null");

        try {
            Integer.parseInt("thirty");
        } catch (NumberFormatException e) {
            System.out.println("error: " + e.getMessage());
        }

        var b = new StringBuilder();
        for (int i = 0; i < 3; i++) b.append(i).append(';');
        System.out.println(b);
    }
}
