import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;

public class Main {
    public static void main(String[] args) {
        int[] week = new int[7]; // fixed length, but not part of the type
        week[0] = 3;
        System.out.println("week: " + Arrays.toString(week) + " len: " + week.length);

        List<Integer> scores = new ArrayList<>(List.of(90, 85, 77));
        scores.add(60);
        System.out.println("scores: " + scores + " len: " + scores.size());
        System.out.println("first two: " + scores.subList(0, 2));
        System.out.println("last: " + scores.get(scores.size() - 1));

        int total = 0;
        for (int s : scores) {
            total += s;
        }
        System.out.println("total: " + total);
    }
}
