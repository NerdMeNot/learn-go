// Four virtual threads update one ConcurrentHashMap.
void main() {
    var counts = new ConcurrentHashMap<Integer, Integer>();
    try (var ex = Executors.newVirtualThreadPerTaskExecutor()) {
        for (int g = 0; g < 4; g++) {
            int id = g;
            ex.submit(() -> {
                for (int i = 0; i < 100_000; i++) {
                    counts.merge((id + i) % 10, 1, Integer::sum);
                }
            });
        }
    } // close() waits for every task
    int total = counts.values().stream().mapToInt(Integer::intValue).sum();
    IO.println(counts.size() + " keys, total " + total);
}
