import java.nio.charset.StandardCharsets;
import java.util.HashMap;
import java.util.Map;

public class Main {
    static final int MAX_OWNER_LEN = 20; // constants in UPPER_SNAKE_CASE

    static class AccountNotFoundException extends RuntimeException {
        AccountNotFoundException(String message) { super(message); }
    }

    static class Account {
        private final int id;
        private String owner = "";

        Account(int id) { this.id = id; }

        public int getId() { return id; }
        public String getOwner() { return owner; }

        public void setOwner(String name) {
            if (name.getBytes(StandardCharsets.UTF_8).length > MAX_OWNER_LEN) {
                throw new IllegalArgumentException(
                    String.format("owner \"%s\": longer than %d bytes", name, MAX_OWNER_LEN));
            }
            owner = name;
        }
    }

    static class Store {
        private final Map<Integer, Account> byId = new HashMap<>(Map.of(7, new Account(7)));

        Account find(int id) {
            Account a = byId.get(id);
            if (a == null) throw new AccountNotFoundException("find " + id + ": account not found");
            return a;
        }
    }

    public static void main(String[] args) {
        Store s = new Store();
        Account a = s.find(7);
        a.setOwner("Ana");
        System.out.println("owner: " + a.getOwner());
        try {
            a.setOwner("Anastasia Konstantinova");
        } catch (IllegalArgumentException e) {
            System.out.println("too long: " + e.getMessage());
        }
        try {
            s.find(8);
        } catch (AccountNotFoundException e) {
            System.out.println("error: " + e.getMessage());
            System.out.println("not found? " + (e instanceof AccountNotFoundException));
        }
    }
}
