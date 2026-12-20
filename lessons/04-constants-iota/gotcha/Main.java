public class Main {
    enum Role { ADMIN, EDITOR, VIEWER }

    static class User {
        String name;
        Role role; // the role is set later, after sign-up

        User(String name) {
            this.name = name;
        }
    }

    public static void main(String[] args) {
        User u = new User("guest");
        if (u.role == Role.ADMIN) {
            System.out.println(u.name + " can delete everything");
        } else {
            System.out.println(u.name + " has limited access");
        }
    }
}
