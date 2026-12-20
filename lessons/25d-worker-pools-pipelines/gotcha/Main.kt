import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking

fun main() = runBlocking {
    val jobs = Channel<Int>()
    val results = Channel<Int>(3) // a slot for each worker, as in the Go version
    coroutineScope { // wait for the workers to finish...
        repeat(3) {
            launch {
                for (n in jobs) results.send(n * n)
            }
        }
        launch {
            for (n in 1..10) jobs.send(n)
            jobs.close()
        }
    }
    results.close()
    var sum = 0
    for (sq in results) sum += sq // ...then add up what they sent
    println("sum of squares: $sum")
}
