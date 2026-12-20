public class Main {
    static class AgeError extends Exception {
        AgeError(String message) { super(message); }
    }

    static AgeError checkAge(int age) {
        if (age < 0 || age > 150) return new AgeError("age " + age + " is out of range");
        return null;
    }

    static Exception validate(String name, int age) {
        if (name.isEmpty()) return new IllegalArgumentException("name is empty");
        if (age == 0) return null; // the age is optional
        return checkAge(age);
    }

    public static void main(String[] args) {
        Exception err = validate("Ana", 30);
        if (err != null) {
            System.out.println("invalid: " + err.getMessage());
        } else {
            System.out.println("valid");
        }
    }
}
