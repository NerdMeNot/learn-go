import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.joinAll
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

var total = 0
val mutex = Mutex()

fun main() = runBlocking {
    // Four coroutines on Dispatchers.Default's threads each add 1 to one shared total, 100,000 times.
    val workers = List(4) {
        launch(Dispatchers.Default) {
            repeat(100_000) {
                mutex.withLock { total++ }
            }
        }
    }
    workers.joinAll()
    println("total: $total")
}
