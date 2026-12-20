import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.sync.Semaphore
import kotlinx.coroutines.sync.withPermit

var running = 0 // runBlocking runs every coroutine here on one thread
var most = 0

suspend fun shout(word: String): String {
    running++
    most = maxOf(most, running)
    delay(word.length * 10L) // the slow part
    running--
    return word.uppercase()
}

// coroutineScope waits for every child; awaitAll keeps the order of the items.
suspend fun <T, U> parallelMap(items: List<T>, limit: Int, f: suspend (T) -> U): List<U> = coroutineScope {
    val slots = Semaphore(limit)
    items.map { item -> async { slots.withPermit { f(item) } } }.awaitAll()
}

fun main() = runBlocking {
    val words = listOf("pipelines", "go", "worker", "fan", "out", "in")
    println(parallelMap(words, 3, ::shout))
    println("calls at once, at most: $most")
}
