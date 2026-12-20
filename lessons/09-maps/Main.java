import java.util.HashMap;
import java.util.Map;
import java.util.TreeSet;

public class Main {
    public static void main(String[] args) {
        Map<String, Integer> ages = new HashMap<>(Map.of("ana", 30, "bo", 25));
        ages.put("cy", 41);

        System.out.println("ana: " + ages.get("ana"));
        System.out.println("zed: " + ages.getOrDefault("zed", 0)); // get would give null

        System.out.println("zed there? " + ages.containsKey("zed") + " " + ages.getOrDefault("zed", 0));

        ages.remove("bo");
        System.out.println("len: " + ages.size());

        for (String name : new TreeSet<>(ages.keySet())) {
            System.out.println(name + " " + ages.get(name));
        }
    }
}
