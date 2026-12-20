import kotlinx.coroutines.delay
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeoutOrNull

var running = 0 // every coroutine here runs on runBlocking's one thread

suspend fun search(query: String): String {
    running++
    try {
        delay(200) // a slow backend
        return "results for $query"
    } finally {
        running-- // runs when the search finishes or is cancelled
    }
}

// searchWithTimeout gives up after limitMs; withTimeoutOrNull cancels the search itself.
suspend fun searchWithTimeout(query: String, limitMs: Long): String =
    withTimeoutOrNull(limitMs) { search(query) } ?: "search timed out"

fun main() = runBlocking {
    for (q in listOf("go", "select", "timeout")) {
        println("$q: ${searchWithTimeout(q, 50)}")
    }
    delay(1000) // long after every search has finished
    println("searches still running a second later: $running")
}
