import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.job
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking

fun query(replica: String) = "result from $replica"

// first asks every replica and returns the first answer.
suspend fun first(replicas: List<String>): String = coroutineScope {
    val ch = Channel<String>() // rendezvous, like Go's unbuffered channel
    for (r in replicas) launch { ch.send(query(r)) }
    ch.receive() // coroutineScope returns only when all three senders have finished
}

fun main() = runBlocking {
    println("coroutines before: ${coroutineContext.job.children.count()}")
    repeat(5) { first(listOf("a", "b", "c")) }
    println("coroutines after: ${coroutineContext.job.children.count()}")
}
