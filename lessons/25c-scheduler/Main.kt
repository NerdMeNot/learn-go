import java.io.File
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking

fun osThreads(): String =
    File("/proc/self/status").readLines().first { it.startsWith("Threads:") }.split(Regex("\\s+"))[1]

fun main() {
    val tasks = 1000
    val start = System.nanoTime()
    runBlocking(Dispatchers.Default) {
        repeat(tasks) {
            launch { delay(1000) } // waiting, not computing: the coroutine suspends
        }
        println("coroutines waiting: $tasks")
        println("OS threads: ${osThreads()}")
    } // runBlocking returns when every child coroutine has finished
    println("all done in under 2s: ${System.nanoTime() - start < 2_000_000_000L}")
}
