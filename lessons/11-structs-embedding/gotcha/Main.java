import java.util.List;

public class Main {
    static class User {
        String name;
        boolean active;

        User(String name) {
            this.name = name;
        }

        public String toString() {
            return "{" + name + " " + active + "}";
        }
    }

    public static void main(String[] args) {
        List<User> users = List.of(new User("ana"), new User("bo"));
        for (User u : users) {
            u.active = true;
        }
        System.out.println(users);
    }
}
