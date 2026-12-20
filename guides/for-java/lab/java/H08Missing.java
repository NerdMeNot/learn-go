// The same switch with one case left out.
enum Level { LOW, MEDIUM, HIGH }

String label(Level l) {
    return switch (l) {
        case LOW -> "low";
        case MEDIUM -> "medium";
    };
}

void main() {
    IO.println(label(Level.HIGH));
}
