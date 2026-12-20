// describe() calls sound(), and the subclass's override is the one that runs.
class Animal {
  sound() { return "..."; }
  describe() { return "it says " + this.sound(); }
}

class Dog extends Animal {
  override sound() { return "woof"; }
}

const d = new Dog();
console.log(d.sound());
console.log(d.describe());
