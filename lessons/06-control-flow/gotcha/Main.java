public class Main {
    public static void main(String[] args) {
        String[] commands = {"add", "add", "quit", "add"};
        int added = 0;
        for (String cmd : commands) {
            switch (cmd) {
                case "add":
                    added++;
                    break;
                case "quit":
                    System.out.println("quitting");
                    break; // stop reading commands
            }
        }
        System.out.println("added: " + added);
    }
}
