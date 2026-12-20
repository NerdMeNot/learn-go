public class Main {
    // Static fields are set in the order they are written, when the class is
    // first used. Writing total above base is an "illegal forward reference".
    static final int BASE = trace("base", 21);
    static final int TOTAL = trace("total", BASE * 2);

    static int trace(String name, int v) {
        System.out.println("set " + name + " = " + v);
        return v;
    }

    // A static block runs in the same top-to-bottom order as the fields.
    static {
        System.out.println("init: total is " + TOTAL);
    }

    public static void main(String[] args) {
        System.out.println("main: total is " + TOTAL);
    }
}
