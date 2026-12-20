public class Main {
    static String shorten(String s, int n) {
        if (s.length() <= n) return s;
        return s.substring(0, n) + "…";
    }

    public static void main(String[] args) {
        for (String name : new String[] {"Ana Lima", "José Álvarez", "Zoë"}) {
            System.out.println(shorten(name, 4));
        }
    }
}
