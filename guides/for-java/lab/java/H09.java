// try-with-resources closes each resource at the end of its block.
record Res(String name) implements AutoCloseable {
    Res {
        IO.println("open " + name);
    }

    public void close() {
        IO.println("close " + name);
    }
}

void main() {
    for (var n : List.of("a", "b", "c")) {
        try (var r = new Res(n)) {
            IO.println("use " + r.name());
        }
    }
    IO.println("loop done");
}
