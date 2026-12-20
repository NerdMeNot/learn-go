// A wildcard parameter takes a list of any element type.
void printAll(List<?> xs) {
    for (var x : xs) {
        IO.print(x + " ");
    }
    IO.println("");
}

double sum(List<? extends Number> xs) {
    double total = 0;
    for (var x : xs) {
        total += x.doubleValue();
    }
    return total;
}

void main() {
    List<String> names = List.of("ana", "bo");
    printAll(names);
    IO.println(sum(List.of(1, 2, 3)) + " " + sum(List.of(0.5, 0.25)));
}
