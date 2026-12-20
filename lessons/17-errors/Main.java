public class Main {
    static class OutOfRange extends Exception {
        OutOfRange(String message) { super(message); }
    }

    static int parsePort(String s) throws OutOfRange {
        int n;
        try {
            n = Integer.parseInt(s);
        } catch (NumberFormatException e) {
            throw new IllegalArgumentException("parse port \"" + s + "\": " + e.getMessage(), e);
        }
        if (n < 1 || n > 65535) throw new OutOfRange("parse port \"" + s + "\": port out of range");
        return n;
    }

    public static void main(String[] args) {
        for (String s : new String[] {"8080", "eighty", "70000"}) {
            try {
                System.out.println("port: " + parsePort(s));
            } catch (OutOfRange e) {
                System.out.println("out of range: " + e.getMessage());
            } catch (IllegalArgumentException e) {
                System.out.println("error: " + e.getMessage());
            }
        }
    }
}
