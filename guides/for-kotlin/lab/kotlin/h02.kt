// toIntOrNull() gives null for bad input, and the type makes you deal with it.
fun main() {
    val port = "80a".toIntOrNull()
    if (port == null) {
        println("bad port: 80a")
    } else {
        println("listening on port $port")
    }
}
