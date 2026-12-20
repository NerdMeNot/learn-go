// Writing into a read-only List does not compile.
fun normalise(xs: List<Int>): List<Int> {
    for (i in xs.indices) {
        if (xs[i] < 0) xs[i] = 0
    }
    return xs
}

fun main() {
    println(normalise(listOf(5, -2, 7)))
}
