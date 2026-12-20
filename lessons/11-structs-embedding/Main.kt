data class Point(val x: Int, val y: Int)

fun main() {
    val p = Point(x = 1, y = 2)
    val q = p.copy(x = 10)

    println("p: $p")
    println("q: $q")
    println("p == Point(1, 2): ${p == Point(1, 2)}")
}
