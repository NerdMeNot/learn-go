import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.channels.SendChannel
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking

// produce sends each word on out, then closes out to say there are no more.
suspend fun produce(text: String, out: SendChannel<String>) {
    for (w in text.split(" ")) {
        out.send(w) // suspends until main is ready to receive
    }
    out.close()
}

fun main() = runBlocking {
    val words = Channel<String>() // a rendezvous channel: no buffer, like Go's unbuffered one
    launch { produce("share memory by communicating", words) }

    for (w in words) { // receives until words is closed and empty
        println("got: $w")
    }

    val r = words.receiveCatching() // receive() would throw on a closed channel
    println("after close: value=${r.getOrNull()}, isClosed=${r.isClosed}")
}
