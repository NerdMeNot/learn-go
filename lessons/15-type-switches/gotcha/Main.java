import java.util.Map;

public class Main {
    public static void main(String[] args) {
        // The JDK has no JSON parser. This map holds what a decoder that reads
        // every number as a double, as Go's does, would give.
        Map<String, Object> data = Map.of("name", "Ana", "age", 30.0);

        String name = (String) data.get("name");
        int age = (Integer) data.get("age");
        System.out.println(name + " next year: " + (age + 1));
    }
}
