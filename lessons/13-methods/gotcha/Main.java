public class Main {
    static class Cart {
        int items;
        int total;

        void add(int price) {
            items++;
            total += price;
        }
    }

    public static void main(String[] args) {
        var cart = new Cart();
        cart.add(12);
        cart.add(3);
        System.out.println("items: " + cart.items + " total: " + cart.total);
    }
}
