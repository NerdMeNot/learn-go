public class Main {
    // No pointers to variables: wrap the number in an object the method can change.
    static class Box {
        int n;
    }

    static void doubleIt(Box b) {
        b.n *= 2;
    }

    public static void main(String[] args) {
        Box x = new Box();
        x.n = 21;
        System.out.println("x: " + x.n);
        x.n = 22;
        System.out.println("x after x.n = 22: " + x.n);

        doubleIt(x);
        System.out.println("x after doubleIt(x): " + x.n);

        Box none = null;
        System.out.println("none == null: " + (none == null));
    }
}
