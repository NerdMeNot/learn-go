import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.joinAll
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking

var total = 0

fun main() = runBlocking {
    // Four coroutines on Dispatchers.Default's threads each add 1 to one shared total,
    // a million times (at 100,000, one can finish before the next has started).
    val workers = List(4) {
        launch(Dispatchers.Default) {
            repeat(1_000_000) { total++ }
        }
    }
    workers.joinAll()
    println("total: $total")
}
