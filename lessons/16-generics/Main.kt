fun <T : Comparable<T>> largest(xs: List<T>): T {
    var best = xs[0]
    for (x in xs.drop(1)) {
        if (x > best) best = x
    }
    return best
}

class Stack<T> {
    private val items = mutableListOf<T>()
    fun push(x: T) { items.add(x) }
    fun pop(): T? = items.removeLastOrNull()
}

fun main() {
    println("largest int: ${largest(listOf(3, 9, 4))}")
    println("largest string: ${largest(listOf("pear", "apple", "fig"))}")

    val s = Stack<String>()
    s.push("a")
    s.push("b")
    println("pop: ${s.pop()}")
    s.pop()
    println("pop on empty: ${s.pop()}")
}
