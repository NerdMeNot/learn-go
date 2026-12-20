import java.util.List;

public class Main {
    record User(String name, int age) {}

    static User find(List<User> users, String name) {
        for (User u : users) {
            if (u.name().equals(name)) {
                return u;
            }
        }
        return null;
    }

    public static void main(String[] args) {
        List<User> users = List.of(new User("ana", 30), new User("bo", 25));
        System.out.println("ana is " + find(users, "ana").age());
        System.out.println("cy is " + find(users, "cy").age());
    }
}
