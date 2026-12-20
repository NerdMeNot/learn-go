import java.util.ArrayList;
import java.util.List;

public class Main {
    public static void main(String[] args) {
        List<String> queue = new ArrayList<>();
        queue.addAll(List.of("a", "b", "c"));
        System.out.println("queue: " + queue + " len: " + queue.size());

        String next = queue.remove(0); // drop the first element
        System.out.println("next: " + next + " rest: " + queue);

        List<String> more = List.of("d", "e");
        queue.addAll(more);
        System.out.println("queue: " + queue);

        List<String> backup = new ArrayList<>(queue);
        queue.set(0, "B");
        System.out.println("queue: " + queue + " backup: " + backup);

        queue.remove(1);
        System.out.println("after delete: " + queue);
    }
}
