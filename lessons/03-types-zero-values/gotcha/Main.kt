data class Plan(val name: String, val days: Int)

fun main() {
    val p = Plan("monthly", 30)
    val ms = p.days * 24 * 60 * 60 * 1000
    println("trial length in ms: $ms")
}
