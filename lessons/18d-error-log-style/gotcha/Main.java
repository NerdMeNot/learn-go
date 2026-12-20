import java.util.logging.Level;
import java.util.logging.Logger;

public class Main {
    public static void main(String[] args) {
        System.setProperty("java.util.logging.SimpleFormatter.format", "level=%4$s msg=%5$s%n");
        Logger log = Logger.getLogger("main");
        String user = "ana";
        // java.util.logging fills {0} from the parameter (MessageFormat).
        log.log(Level.INFO, "user {0} logged in", user);
    }
}
