import java.util.concurrent.atomic.AtomicLong
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking

// Kotlin on the JVM uses java.util.concurrent.atomic for atomics.
class Stats {
    val requests = AtomicLong()
    val slowest = AtomicLong()

    fun observe(ms: Long) {
        requests.incrementAndGet()
        slowest.accumulateAndGet(ms, ::maxOf) // a compare-and-set loop inside
    }
}

fun main() = runBlocking {
    val stats = Stats()
    val handlers = (0 until 4).map { w ->
        launch(Dispatchers.Default) { // coroutines on a pool of threads, one per core
            for (i in 0 until 1000) stats.observe(((i * 7 + w * 13) % 997).toLong()) // made-up latencies
        }
    }
    handlers.forEach { it.join() }
    println("requests: ${stats.requests.get()}")
    println("slowest: ${stats.slowest.get()} ms")
}
