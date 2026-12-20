// runBlocking waits for every coroutine launched inside it.
import kotlinx.coroutines.*

fun main() = runBlocking {
    repeat(3) { i ->
        launch {
            delay(100)
            println("worker $i done")
        }
    }
    println("started 3 workers")
}
