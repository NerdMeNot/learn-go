public class Main {
    record Point(int x, int y) {}

    public static void main(String[] args) {
        Point p = new Point(1, 2);
        Point q = new Point(10, p.y()); // records cannot change, so make a new one

        System.out.println("p: " + p);
        System.out.println("q: " + q);
        System.out.println("p.equals(new Point(1, 2)): " + p.equals(new Point(1, 2)));
    }
}
