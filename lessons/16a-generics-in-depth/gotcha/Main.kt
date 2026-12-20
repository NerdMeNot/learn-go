interface Setter {
    fun set(s: String)
}

class Celsius : Setter {
    var value = 0.0
    override fun set(s: String) {
        value = s.toDouble()
    }
}

// A type parameter is not a class, so it cannot be called to make one.
fun <T : Setter> parseAll(xs: List<String>): List<T> {
    val out = mutableListOf<T>()
    for (s in xs) {
        val t = T()
        t.set(s)
        out.add(t)
    }
    return out
}

fun main() {
    println(parseAll<Celsius>(listOf("21.5", "19")).map { it.value })
}
