fun atoi(s: String): Pair<Int, Exception?> =
    try {
        Pair(s.toInt(), null)
    } catch (e: NumberFormatException) {
        Pair(0, e)
    }

fun sum(fields: List<String>): Pair<Int, Exception?> {
    var total = 0
    val err: Exception? = null
    for (f in fields) {
        val (n, err) = atoi(f) // a new err, for this loop body only
        if (err != null) {
            break
        }
        total += n
    }
    return Pair(total, err)
}

fun main() {
    val (total, err) = sum(listOf("10", "20", "x", "5"))
    println("total: $total")
    println("err: $err")
}
