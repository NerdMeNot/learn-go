import java.util.ArrayList;
import java.util.Collections;
import java.util.Comparator;
import java.util.List;
import java.util.Map;
import java.util.TreeSet;

public class Main {
    record Player(String name, int score) {}

    public static void main(String[] args) {
        List<Player> players = new ArrayList<>(List.of(
            new Player("cy", 70), new Player("ana", 90), new Player("bo", 70), new Player("di", 85)));
        // Highest score first; equal scores by name.
        players.sort(Comparator.comparingInt(Player::score).reversed().thenComparing(Player::name));
        System.out.println("ranked: " + players);

        List<Integer> scores = new ArrayList<>(List.of(70, 90, 70, 85));
        Collections.sort(scores);
        System.out.println("sorted: " + scores);
        int i = Collections.binarySearch(scores, 85);
        System.out.println("85 at index " + i + " " + (i >= 0));
        System.out.println("has 100? " + scores.contains(100));
        System.out.println("min, max: " + Collections.min(scores) + " " + Collections.max(scores));
        System.out.println("unique: " + scores.stream().distinct().toList());

        Map<String, Integer> ages = Map.of("cy", 41, "ana", 30, "bo", 25);
        System.out.println("keys: " + new TreeSet<>(ages.keySet()));
    }
}
