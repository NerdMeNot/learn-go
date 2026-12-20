import kotlinx.coroutines.joinAll
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.yield

var total = 0

fun main() = runBlocking {
    // No dispatcher: the four coroutines share runBlocking's one thread and take turns.
    val workers = List(4) {
        launch {
            repeat(100_000) { i ->
                total++
                if (i % 1000 == 0) yield() // let the others run
            }
        }
    }
    workers.joinAll()
    println("total: $total, on ${Thread.currentThread().name}")
}
