public class Main {
    public static void main(String[] args) {
        int count = 0; // a local must be given a value before it is read
        var name = "Ada";
        String city = "London";

        int x = 1, y = 2;
        int tmp = x; // no multiple assignment: swap through a temporary
        x = y;
        y = tmp;

        count = count + 1;
        System.out.println("count: " + count);
        System.out.println("name: " + name + " city: " + city);
        System.out.println("x: " + x + " y: " + y);
    }
}
