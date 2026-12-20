public class Main {
    // A record is the nearest thing to a named value type with methods.
    record Celsius(double degrees) {
        double fahrenheit() { return degrees * 9 / 5 + 32; }
    }

    static class Counter {
        final String name;
        int n;
        Counter(String name) { this.name = name; }
        String describe() { return name + "=" + n; }
        void add(int k) { n += k; } // this is always a reference to the object
    }

    public static void main(String[] args) {
        var boiling = new Celsius(100);
        System.out.printf("boiling: %.0f%n", boiling.fahrenheit());

        var c = new Counter("visits");
        c.add(2);
        c.add(3);
        System.out.println("counter: " + c.describe());
    }
}
