public class Main {
    static void saveReport(int total) {
        try {
            Thread.sleep(50); // stands in for slow work
        } catch (InterruptedException e) {
            return;
        }
        System.out.println("saved report: total " + total);
    }

    public static void main(String[] args) {
        int total = 3 + 4 + 5;
        Thread.startVirtualThread(() -> saveReport(total)); // save in the background
        System.out.println("total: " + total);
    }
}
