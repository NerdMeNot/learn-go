import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.yield

var counter = 0L

fun main() {
    // runBlocking runs its coroutines on this one thread: the nearest thing to GOMAXPROCS(1).
    runBlocking {
        repeat(2) {
            launch {
                repeat(100_000_000) { i ->
                    counter++
                    if (i % 1000 == 0) yield() // let the other coroutine run
                }
            }
        }
    } // runBlocking waits for both coroutines
    println("counter: $counter")
}
