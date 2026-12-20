import java.util.List;
import java.util.stream.Collectors;

public class Main {
    record User(String name, int age, List<String> tags) {}

    // The JDK has no JSON parser or encoder; projects add a library such as Jackson
    // or Gson. This program skips the decoding and writes the JSON out by hand.
    static String toJson(User u) {
        String tags = u.tags().stream().map(t -> "\"" + t + "\"").collect(Collectors.joining(","));
        return "{\"name\":\"" + u.name() + "\",\"age\":" + u.age() + ",\"tags\":[" + tags + "]}";
    }

    public static void main(String[] args) {
        User u = new User("Ana", 30, List.of("admin", "dev"));
        System.out.println("decoded: " + u + " (built by hand: no parser in the JDK)");
        System.out.println("next year: " + (u.age() + 1));

        u = new User(u.name(), u.age() + 1, u.tags());
        System.out.println("encoded: " + toJson(u));
    }
}
