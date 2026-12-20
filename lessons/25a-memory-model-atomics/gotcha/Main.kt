import java.util.concurrent.Executors
import java.util.concurrent.atomic.AtomicInteger
import java.util.concurrent.atomic.AtomicLong
import kotlinx.coroutines.asCoroutineDispatcher
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking

class Limiter(private val limit: Long) {
    private val used = AtomicLong()

    fun allow(): Boolean {
        if (used.get() < limit) {
            used.incrementAndGet()
            return true
        }
        return false
    }
}

fun main() = runBlocking {
    // four threads of our own: Dispatchers.Default has one per core, and the handlers wait for each other
    val pool = Executors.newFixedThreadPool(4).asCoroutineDispatcher()
    var over = 0
    repeat(1000) {
        val limiter = Limiter(100)
        val admitted = AtomicLong()
        val ready = AtomicInteger() // the four handlers start together
        val handlers = List(4) {
            launch(pool) {
                ready.incrementAndGet()
                while (ready.get() < 4) Thread.yield() // spin until all four are here
                repeat(100) { if (limiter.allow()) admitted.incrementAndGet() }
            }
        }
        handlers.forEach { it.join() }
        if (admitted.get() > 100) over++
    }
    pool.close()
    println("rounds that let in more than 100 requests: $over of 1000")
}
