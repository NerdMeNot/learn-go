import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.selects.onTimeout
import kotlinx.coroutines.selects.select
import kotlinx.coroutines.withTimeoutOrNull

suspend fun search(query: String): String {
    delay(200) // a slow backend
    return "results for $query"
}

// The Go version, line for line: a child sends on a rendezvous channel, select times out.
@OptIn(ExperimentalCoroutinesApi::class)
suspend fun searchWithTimeout(query: String, limitMs: Long): String = coroutineScope {
    val ch = Channel<String>()
    launch { ch.send(search(query)) }
    select {
        ch.onReceive { it }
        onTimeout(limitMs) { "search timed out" }
    } // coroutineScope still waits for the child, stuck in send
}

fun main() = runBlocking {
    val r = withTimeoutOrNull(2000) { searchWithTimeout("go", 50) }
    println("returned within 2s: ${r ?: "no, still waiting"}")
}
