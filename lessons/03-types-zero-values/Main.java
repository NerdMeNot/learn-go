public class Main {
    // Fields get default values; a local variable must be assigned before it is read.
    static int count;
    static double price;
    static String name;
    static boolean done;

    public static void main(String[] args) {
        System.out.println("count=" + count + " price=" + price + " name=" + name + " done=" + done);

        int n = 7;
        double half = n / 2.0; // n / 2 would be integer division, 3
        System.out.println("half: " + half);
        System.out.println("back to int: " + (int) half);
        System.out.println("as text: " + n + " items"); // + converts the int for you
    }
}
