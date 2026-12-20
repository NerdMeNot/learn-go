var err = Validate("Ana", 30);
if (err != null)
{
    Console.WriteLine($"invalid: {err.Message}");
}
else
{
    Console.WriteLine("valid");
}

static AgeError? CheckAge(int age) =>
    age < 0 || age > 150 ? new AgeError($"age {age} is out of range") : null;

static Exception? Validate(string name, int age)
{
    if (name == "") return new ArgumentException("name is empty");
    if (age == 0) return null; // the age is optional
    return CheckAge(age);
}

class AgeError(string message) : Exception(message);
