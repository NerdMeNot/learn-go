import kotlinx.coroutines.TimeoutCancellationException
import kotlinx.coroutines.delay
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout

suspend fun process(jobs: Int) {
    repeat(jobs) { delay(50) } // the work for one job
}

fun main() = runBlocking {
    val start = System.nanoTime()
    var err = "null"
    try {
        withTimeout(100) { process(10) }
    } catch (e: TimeoutCancellationException) {
        err = "TimeoutCancellationException"
    }
    println("err: $err")
    println("stopped near the 100ms deadline: ${(System.nanoTime() - start) / 1_000_000 < 200}")
}
