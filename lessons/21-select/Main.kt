import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.channels.ReceiveChannel
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.selects.onTimeout
import kotlinx.coroutines.selects.select

// fetch asks a mirror for a file; the answer arrives on the channel it returns.
fun CoroutineScope.fetch(mirror: String, delayMs: Long): ReceiveChannel<String> {
    val ch = Channel<String>(1) // room for the answer, so a late sender never waits
    launch {
        delay(delayMs)
        ch.send(mirror)
    }
    return ch
}

@OptIn(ExperimentalCoroutinesApi::class) // onTimeout is still marked experimental
fun main() = runBlocking {
    val a = fetch("mirror-a", 300)
    val b = fetch("mirror-b", 30)

    select { // wait for whichever is ready first
        a.onReceive { println("first answer: $it") }
        b.onReceive { println("first answer: $it") }
        onTimeout(150) { println("no answer in 150ms") }
    }

    val c = fetch("mirror-c", 500)
    select {
        c.onReceive { println("answer: $it") }
        onTimeout(150) { println("mirror-c: no answer in 150ms") }
    }
}
