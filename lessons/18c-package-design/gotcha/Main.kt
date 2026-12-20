data class Client(val timeout: Int)

object Config {
    var timeout = 0

    // "init": set up the configuration before anything else uses it.
    init {
        timeout = 5
    }

    // client is made from the configuration.
    val client = Client(timeout)
}

fun main() {
    println("client timeout: ${Config.client.timeout}s")
}
