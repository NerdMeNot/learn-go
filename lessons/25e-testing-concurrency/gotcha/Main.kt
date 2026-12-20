import kotlinx.coroutines.awaitCancellation
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking

fun main() = runBlocking {
    // A leak check: start a watcher, cancel it, see whether it has finished.
    val watcher = launch { awaitCancellation() }
    watcher.cancel() // the watcher stops: nothing leaks
    println("leaked coroutines: ${if (watcher.isCompleted) 0 else 1}")
}
