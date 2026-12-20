fun describe(v: Any?): String = when (v) {
    null -> "nothing"
    is Int -> "int $v, doubled ${v * 2}" // v is smart-cast to Int here
    is String -> "string \"$v\", ${v.toByteArray().size} bytes"
    is IntArray -> "slice of ${v.size} ints"
    else -> "something else: $v"
}

fun main() {
    for (v in listOf<Any?>(42, "héllo", intArrayOf(1, 2, 3), null, 2.5)) {
        println(describe(v))
    }

    val v: Any = "hi"
    val s = v as? String // a safe cast: null if it isn't one
    println("string? ${s ?: ""} ${s != null}")
    val n = v as? Int
    println("int? ${n ?: 0} ${n != null}")
}
