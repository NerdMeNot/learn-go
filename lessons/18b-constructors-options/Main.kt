import kotlin.time.Duration
import kotlin.time.Duration.Companion.seconds

// The primary constructor, with a default value; init runs the checks.
class Server(val addr: String, val timeout: Duration = 30.seconds) {
    init {
        require(addr.isNotEmpty()) { "server: empty address" }
    }
}

fun main() {
    val s = Server("localhost:8080")
    println("server: ${s.addr} ${s.timeout}")

    try {
        Server("", timeout = 5.seconds) // a named argument
    } catch (e: IllegalArgumentException) {
        println("error: ${e.message}")
    }

    val b = StringBuilder() // a constructor call, without `new`
    b.append("made by a constructor, ")
    b.append("ready")
    println(b)
}
