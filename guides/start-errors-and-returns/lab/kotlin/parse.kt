// Parse a number from input, and report the failure.
fun main() {
    for (s in listOf("42", "forty-two")) {
        try {
            println("\"$s\": got ${s.toInt()}")
        } catch (e: NumberFormatException) {
            println("\"$s\": failed: ${e.message}")
        }
    }

    println("toIntOrNull: ${"forty-two".toIntOrNull()}")

    val result = runCatching { "forty-two".toInt() }
    println("runCatching: isFailure=${result.isFailure}, ${result.exceptionOrNull()}")
    println("getOrElse: ${result.getOrElse { -1 }}")
}
