import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking

// Coroutines have no condition variable: a Channel with a capacity is the bounded
// queue. send suspends while it is full, receive while it is empty.
fun main() = runBlocking {
    val q = Channel<Int>(capacity = 2)
    val sums = LongArray(2)
    coroutineScope {
        for (p in 0 until 2) launch { repeat(50) { i -> q.send(p * 100 + i) } }
        for (c in 0 until 2) launch { repeat(50) { sums[c] += q.receive() } }
    }
    println("total of the 100 items: ${sums.sum()}")
    var left = 0
    while (q.tryReceive().isSuccess) left++
    println("left in the queue: $left")
}
