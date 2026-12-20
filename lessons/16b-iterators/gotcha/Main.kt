class Tree(val value: Int, val left: Tree? = null, val right: Tree? = null) : Sequence<Int> {
    override fun iterator(): Iterator<Int> = sequence {
        left?.let { yieldAll(it) }
        yield(value)
        right?.let { yieldAll(it) }
    }.iterator()
}

fun main() {
    val tree = Tree(4, Tree(2, Tree(1), Tree(3)), Tree(6, Tree(5), Tree(7)))
    for (v in tree) {
        if (v > 2) break
        println("v: $v")
    }
    println("done")
}
