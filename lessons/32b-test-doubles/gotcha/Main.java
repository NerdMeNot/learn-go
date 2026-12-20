import java.util.ArrayList;
import java.util.List;

public class Main {
    interface Mailer {
        void send(String to, String subject);
    }

    static class SpyMailer implements Mailer {
        final List<String> sent = new ArrayList<>();
        public void send(String to, String subject) { sent.add(to); }
    }

    static void welcome(Mailer m, List<String> users) {
        for (String u : users) m.send(u, "Welcome!");
    }

    public static void main(String[] args) {
        SpyMailer spy = new SpyMailer(); // a reference: welcome gets the same object
        welcome(spy, List.of("ana@example.com", "bo@example.com"));
        System.out.println("mails sent: " + spy.sent.size());
    }
}
