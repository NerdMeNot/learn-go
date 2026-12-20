public class Main {
    static final String GREETING = "hello";
    static final int MAX_RETRIES = 3;

    enum Weekday { SUNDAY, MONDAY, TUESDAY }

    static final int KB = 1 << 10;
    static final int MB = 1 << 20;
    static final int GB = 1 << 30;

    public static void main(String[] args) {
        System.out.println(GREETING + " - retries: " + MAX_RETRIES);
        System.out.println("Sunday: " + Weekday.SUNDAY.ordinal() + " Tuesday: " + Weekday.TUESDAY.ordinal());
        System.out.println("KB: " + KB + " MB: " + MB + " GB: " + GB);
    }
}
