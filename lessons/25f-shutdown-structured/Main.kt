import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withContext

fun main() = runBlocking {
    val jobs = Channel<Int>()
    val worker = launch { // a child of runBlocking: the scope waits for it
        try {
            for (n in jobs) {
                // Cancellation would interrupt delay() mid-job; NonCancellable finishes it.
                withContext(NonCancellable) { delay(50) } // the job
                println("worker: finished job $n")
            }
        } finally {
            println("worker: stopping")
        }
    }

    // No signal API in Kotlin or the JDK: a shutdown hook runs on SIGTERM. It cancels the
    // worker, waits for it, and halts with 0 (the JVM would otherwise exit with 143).
    Runtime.getRuntime().addShutdownHook(Thread {
        runBlocking { worker.cancelAndJoin() }
        println("main: clean exit")
        Runtime.getRuntime().halt(0)
    })

    for (n in 1..3) jobs.send(n)
    val pid = ProcessHandle.current().pid()
    ProcessBuilder("sh", "-c", "kill -TERM $pid").start().waitFor() // what Kubernetes would do
    delay(10_000) // main is still busy when the signal arrives
}
