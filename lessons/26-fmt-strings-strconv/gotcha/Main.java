public class Main {
    record Celsius(double value) {
        @Override
        public String toString() {
            return this + "°C";
        }
    }

    public static void main(String[] args) {
        var t = new Celsius(21.5);
        try {
            System.out.println("now: " + t);
        } catch (StackOverflowError e) { // caught only to print one line instead of the whole trace
            System.out.println(e);
            System.exit(1);
        }
    }
}
