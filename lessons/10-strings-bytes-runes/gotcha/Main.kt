fun shorten(s: String, n: Int): String {
    if (s.length <= n) return s
    return s.take(n) + "…"
}

fun main() {
    for (name in listOf("Ana Lima", "José Álvarez", "Zoë")) {
        println(shorten(name, 4))
    }
}
