// describe() calls sound(), and the subclass's override is the one that runs.
class Animal {
    String sound() { return "..."; }
    String describe() { return "it says " + sound(); }
}

class Dog extends Animal {
    @Override
    String sound() { return "woof"; }
}

void main() {
    var d = new Dog();
    IO.println(d.sound());
    IO.println(d.describe());
}
