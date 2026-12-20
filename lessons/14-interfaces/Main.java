import java.util.List;

public class Main {
    interface Shape {
        double area();
    }

    // Java needs "implements Shape" written on each type.
    record Rect(double w, double h) implements Shape {
        public double area() { return w * h; }
    }

    record Circle(double r) implements Shape {
        public double area() { return Math.PI * r * r; }
    }

    static double total(List<Shape> shapes) {
        return shapes.stream().mapToDouble(Shape::area).sum();
    }

    public static void main(String[] args) {
        List<Shape> shapes = List.of(new Rect(3, 4), new Circle(1));
        for (Shape s : shapes) {
            System.out.printf("area: %.2f%n", s.area());
        }
        System.out.printf("total: %.2f%n", total(shapes));
    }
}
