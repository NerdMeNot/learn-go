fun fib() = sequence {
    var a = 0
    var b = 1
    while (true) {
        yield(a)
        a = b.also { b += a }
    }
}

fun main() {
    val small = fib().takeWhile { it <= 50 }.toList()
    println("under 50: $small")

    val steps = listOf("mix", "bake", "eat")
    for ((i, s) in steps.withIndex().reversed()) {
        println("undo $i $s")
    }
}
