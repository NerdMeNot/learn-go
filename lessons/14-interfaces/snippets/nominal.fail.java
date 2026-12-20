public class Main {
    interface Stringer {
        String toText();
    }

    // Has the method, but does not say "implements Stringer".
    record Temp(double degrees) {
        public String toText() { return String.format("%.1f°C", degrees); }
    }

    static void show(Stringer s) { System.out.println("shown: " + s.toText()); }

    public static void main(String[] args) {
        show(new Temp(21.5));
    }
}
