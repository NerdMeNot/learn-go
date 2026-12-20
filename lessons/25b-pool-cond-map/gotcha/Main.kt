val pool = ArrayDeque<StringBuilder>() // spare buffers

fun greeting(name: String): String {
    val buf = pool.removeLastOrNull() ?: StringBuilder()
    buf.setLength(0)
    buf.append("hello, ").append(name)
    pool.addLast(buf)     // back in the pool...
    return buf.toString() // ...and toString, which copies the characters
}

fun main() {
    val first = greeting("ana")
    val second = greeting("bo")
    println(first)
    println(second)
}
