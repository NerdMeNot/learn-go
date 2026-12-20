import java.util.ArrayList;
import java.util.List;

// Mockito is the usual tool (mock(), verify()); it needs a library, so the spy is a lambda here.
public class Main {
    interface Mailer {
        void send(String to, String subject);
    }

    static void welcome(Mailer mailer, List<String> users) {
        for (String u : users) mailer.send(u, "Welcome!");
    }

    public static void main(String[] args) {
        List<String> sent = new ArrayList<>();
        Mailer spy = (to, subject) -> sent.add(to);
        welcome(spy, List.of("ana@example.com", "bo@example.com"));
        if (!sent.equals(List.of("ana@example.com", "bo@example.com"))) throw new AssertionError(sent);
        System.out.println("ok: sent to " + sent);
    }
}
