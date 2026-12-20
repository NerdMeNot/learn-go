import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.joinAll
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

class Visits {
    private val mutex = Mutex() // guards byPage
    private val byPage = mutableMapOf<String, Int>()

    suspend fun record(page: String) = mutex.withLock {
        byPage[page] = (byPage[page] ?: 0) + 1
    }

    suspend fun count(page: String): Int = mutex.withLock { byPage[page] ?: 0 }
}

fun main() = runBlocking {
    val visits = Visits()
    val workers = List(4) { // four coroutines on Dispatchers.Default's threads, one per core
        launch(Dispatchers.Default) {
            repeat(1000) { i ->
                visits.record("/home")
                if (i % 2 == 0) visits.record("/about")
            }
        }
    }
    workers.joinAll()
    println("/home: ${visits.count("/home")}")
    println("/about: ${visits.count("/about")}")
}
