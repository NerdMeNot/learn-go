// An enum is a closed set, and a switch expression must cover all of it.
enum Level { LOW, MEDIUM, HIGH }

String label(Level l) {
    return switch (l) {
        case LOW -> "low";
        case MEDIUM -> "medium";
        case HIGH -> "high";
    };
}

void main() {
    for (var l : Level.values()) {
        IO.println(l + " " + label(l));
    }
    IO.println(Level.valueOf("HIGH").ordinal());
}
