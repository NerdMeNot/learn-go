import kotlinx.coroutines.TimeoutCancellationException
import kotlinx.coroutines.delay
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout

// fetch stands in for a call to a slow service. delay gives up as soon as the
// coroutine is cancelled, so fetch needs no cancellation code of its own.
suspend fun fetch(name: String, tookMs: Long): String {
    delay(tookMs)
    return "$name: done"
}

fun main() = runBlocking {
    val calls = listOf("fast" to 10L, "slow" to 500L)
    try {
        withTimeout(100) { // one deadline, 100ms from now, for everything in the block
            for ((name, took) in calls) {
                println(fetch(name, took))
            }
        }
    } catch (e: TimeoutCancellationException) {
        println("${e::class.simpleName}: ${e.message}")
    }
}
