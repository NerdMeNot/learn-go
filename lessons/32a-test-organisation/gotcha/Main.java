public class Main {
    static int run() {
        System.out.println("tests ran");
        return 0;
    }

    public static void main(String[] args) {
        System.out.println("setup");
        try {
            System.exit(run()); // halts the JVM: finally does not run
        } finally {
            System.out.println("teardown");
        }
    }
}
