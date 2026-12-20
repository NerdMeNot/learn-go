public class Main {
    static class Temp {
        private final double celsius;

        Temp(double celsius) { this.celsius = celsius; }

        // Go's name for this method, marked as an override of Object.toString.
        @Override
        public String String() {
            return String.format("%.1f°C", celsius);
        }
    }

    public static void main(String[] args) {
        Temp t = new Temp(21.5);
        System.out.println("temperature: " + t);
    }
}
