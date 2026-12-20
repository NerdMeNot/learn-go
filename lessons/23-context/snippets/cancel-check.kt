import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.isActive
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull

fun countPrimes(limit: Int, keepGoing: () -> Boolean): Int {
    var count = 0
    for (n in 2 until limit) {
        if (n % 10_000 == 0 && !keepGoing()) break
        var prime = true
        var d = 2
        while (d * d <= n) {
            if (n % d == 0) { prime = false; break }
            d++
        }
        if (prime) count++
    }
    return count
}

// tryIt runs work with a 20ms timeout and says whether it stopped close to the deadline.
suspend fun tryIt(name: String, work: suspend CoroutineScope.() -> Unit) {
    val start = System.nanoTime()
    withTimeoutOrNull(20) { withContext(Dispatchers.Default) { work() } }
    println("$name: stopped within 100ms: ${(System.nanoTime() - start) / 1_000_000 < 100}")
}

fun main() = runBlocking {
    withContext(Dispatchers.Default) {} // start the thread pool before timing anything
    tryIt("Thread.sleep(300)") { Thread.sleep(300) } // blocks the thread: cancellation waits
    tryIt("a loop that never checks") { countPrimes(5_000_000) { true } }
    tryIt("a loop that checks isActive") { countPrimes(1_000_000_000) { isActive } }
}
