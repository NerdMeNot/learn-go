public class Main {
    record Client(int timeout) {}

    static int timeout;

    // "init": set up the configuration before anything else uses it.
    static {
        timeout = 5;
    }

    // client is made from the configuration.
    static final Client client = new Client(timeout);

    public static void main(String[] args) {
        System.out.println("client timeout: " + client.timeout() + "s");
    }
}
