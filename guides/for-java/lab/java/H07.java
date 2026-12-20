// A variable holds a reference: the method and the second variable change the same object.
class User {
    String name;
    int age;
    User(String name, int age) { this.name = name; this.age = age; }
}

void birthday(User u) { u.age++; }

void main() {
    var ana = new User("ana", 30);
    birthday(ana);
    IO.println("after birthday: " + ana.age);
    var other = ana;
    other.age = 99;
    IO.println("after other.age = 99: " + ana.age);
}
