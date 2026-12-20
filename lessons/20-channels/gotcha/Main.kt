import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.runBlocking

fun check(name: String) = "$name: ok"

fun main() = runBlocking {
    val results = Channel<String>() // rendezvous, the default
    for (name in listOf("ana", "ben")) {
        results.send(check(name)) // queue the result for later
    }
    results.close()

    for (r in results) {
        println(r)
    }
}
