// Describe is written once, in the base class. Through virtual dispatch it calls
// the override of the object's real type.
Animal a = new Dog();
Console.WriteLine(a.Describe());

class Animal
{
    public virtual string Sound() => "...";
    public string Describe() => $"It says {Sound()}";
}

class Dog : Animal
{
    public override string Sound() => "woof";
}
