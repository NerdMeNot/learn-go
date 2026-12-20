class OutOfRange(message: String) : Exception(message)

fun parsePort(s: String): Int {
    val n = s.toIntOrNull() ?: throw IllegalArgumentException("parse port \"$s\": not a whole number")
    if (n !in 1..65535) throw OutOfRange("parse port \"$s\": port out of range")
    return n
}

fun main() {
    for (s in listOf("8080", "eighty", "70000")) {
        try {
            println("port: ${parsePort(s)}")
        } catch (e: OutOfRange) {
            println("out of range: ${e.message}")
        } catch (e: IllegalArgumentException) {
            println("error: ${e.message}")
        }
    }
}
