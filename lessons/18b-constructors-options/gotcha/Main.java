public class Main {
    static class Sharder {
        private final int n;

        Sharder(int n) {
            if (n < 1) throw new IllegalArgumentException("sharder: need at least one shard");
            this.n = n;
        }

        int shard(int key) { return key % n; }
    }

    static class Cache {
        Sharder sharder; // a field nobody set: null
    }

    public static void main(String[] args) {
        Sharder s = new Sharder(4);
        System.out.println("shard: " + s.shard(10));
        Cache c = new Cache();
        System.out.println("shard: " + c.sharder.shard(10));
    }
}
