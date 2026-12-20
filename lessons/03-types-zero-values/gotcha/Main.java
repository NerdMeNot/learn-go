public class Main {
    record Plan(String name, int days) {}

    public static void main(String[] args) {
        Plan p = new Plan("monthly", 30);
        int ms = p.days() * 24 * 60 * 60 * 1000;
        System.out.println("trial length in ms: " + ms);
    }
}
