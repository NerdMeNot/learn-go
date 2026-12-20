import kotlin.time.Duration
import kotlin.time.Duration.Companion.minutes
import kotlin.time.Duration.Companion.nanoseconds
import kotlin.time.TestTimeSource
import kotlin.time.TimeMark
import kotlin.time.TimeSource

// kotlin.time's TestTimeSource is a clock the test moves by hand. (For coroutines,
// kotlinx-coroutines-test's runTest gives delay() a virtual clock, closer to synctest.)
class Cache(private val ttl: Duration, private val clock: TimeSource = TimeSource.Monotonic) {
    private val data = mutableMapOf<String, Pair<String, TimeMark>>()

    fun set(key: String, value: String) {
        data[key] = value to clock.markNow() + ttl
    }

    fun get(key: String): String? {
        val (value, expires) = data[key] ?: return null
        return if (expires.elapsedNow() <= Duration.ZERO) value else null
    }
}

fun main() {
    val clock = TestTimeSource()
    val c = Cache(10.minutes, clock)
    c.set("session", "ana")
    clock += 10.minutes
    check(c.get("session") == "ana") { "expired too early" }
    clock += 1.nanoseconds
    check(c.get("session") == null) { "still there after its ttl" }
    println("ok: cache expiry")
}
