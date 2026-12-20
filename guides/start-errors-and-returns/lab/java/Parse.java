// Parse a number from input, and report the failure.
public class Parse {
    public static void main(String[] args) {
        for (String s : new String[] {"42", "forty-two"}) {
            try {
                int n = Integer.parseInt(s);
                System.out.println("\"" + s + "\": got " + n);
            } catch (NumberFormatException e) {
                System.out.println("\"" + s + "\": failed: " + e.getMessage());
            }
        }
    }
}
