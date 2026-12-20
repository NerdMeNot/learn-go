import java.time.Clock;
import java.time.Duration;
import java.time.Instant;
import java.time.ZoneOffset;
import java.util.HashMap;
import java.util.Map;

// The usual Java way: the code takes a java.time.Clock, and the test passes one it controls.
// (JUnit is not in the JDK; plain checks stand in for it here.)
public class Main {
    static class Cache {
        private final Duration ttl;
        private final Clock clock;
        private final Map<String, Map.Entry<String, Instant>> data = new HashMap<>();
        Cache(Duration ttl, Clock clock) { this.ttl = ttl; this.clock = clock; }
        void set(String k, String v) { data.put(k, Map.entry(v, clock.instant().plus(ttl))); }
        String get(String k) {
            var e = data.get(k);
            return e != null && !clock.instant().isAfter(e.getValue()) ? e.getKey() : null;
        }
    }

    // A clock the test moves by hand.
    static class FakeClock extends Clock {
        Instant now = Instant.EPOCH;
        public Instant instant() { return now; }
        public java.time.ZoneId getZone() { return ZoneOffset.UTC; }
        public Clock withZone(java.time.ZoneId z) { return this; }
    }

    public static void main(String[] args) {
        var clock = new FakeClock();
        var c = new Cache(Duration.ofMinutes(10), clock);
        c.set("session", "ana");
        clock.now = clock.now.plus(Duration.ofMinutes(10));
        if (!"ana".equals(c.get("session"))) throw new AssertionError("expired too early");
        clock.now = clock.now.plusNanos(1);
        if (c.get("session") != null) throw new AssertionError("still there after its ttl");
        System.out.println("ok: cache expiry");
    }
}
