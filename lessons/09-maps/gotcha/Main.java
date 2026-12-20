import java.util.Map;

public class Main {
    static class Inventory {
        Map<String, Integer> counts; // declared, never made
    }

    public static void main(String[] args) {
        Inventory inv = new Inventory();
        System.out.println("apples: " + inv.counts.getOrDefault("apple", 0));
        inv.counts.put("apple", 3);
        System.out.println("apples: " + inv.counts.get("apple"));
    }
}
