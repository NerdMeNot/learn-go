// A List parameter is read-only: the function builds a new list.
fun normalise(xs: List<Int>): List<Int> = xs.map { if (it < 0) 0 else it }

fun main() {
    val scores = listOf(5, -2, 7)
    val clean = normalise(scores)
    println("clean:  $clean")
    println("scores: $scores")
}
