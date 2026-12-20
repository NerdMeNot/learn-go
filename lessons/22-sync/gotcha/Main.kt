import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.joinAll
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

class Counter {
    private val mutex = Mutex()
    var n = 0
        private set

    suspend fun inc() = mutex.withLock { n++ } // `this` is the object itself, never a copy
}

fun main() = runBlocking {
    val c = Counter()
    List(4) { launch(Dispatchers.Default) { repeat(250) { c.inc() } } }.joinAll()
    println("count: ${c.n}")
}
