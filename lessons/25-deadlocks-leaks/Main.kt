import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.job
import kotlinx.coroutines.joinAll
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking

fun main() = runBlocking {
    println("coroutines before: ${coroutineContext.job.children.count()}")

    val jobs = Channel<Int>()
    val results = Channel<Int>()
    val workers = List(3) { // three workers
        launch {
            for (n in jobs) results.send(n * n) // ends when jobs is closed
        }
    }
    launch {
        for (n in 1..5) jobs.send(n)
        jobs.close() // no more jobs: the workers' loops end
    }
    launch {
        workers.joinAll()
        results.close() // every worker is done: the loop below ends
    }

    val squares = mutableListOf<Int>()
    for (sq in results) squares += sq
    squares.sort() // the workers finish in any order
    println("squares: $squares")
    println("coroutines after: ${coroutineContext.job.children.count()}")
}
