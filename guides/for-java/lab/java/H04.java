// A method returns null, and the null converts to the interface as null.
interface Shape { double area(); }

record Square(double side) implements Shape {
    public double area() { return side * side; }
}

Square find(String name) {
    return name.equals("unit") ? new Square(1) : null;
}

void main() {
    Shape s = find("big");
    IO.println("s == null: " + (s == null));
    if (s != null) {
        IO.println("area " + s.area());
    }
}
