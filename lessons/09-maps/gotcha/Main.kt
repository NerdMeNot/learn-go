class Inventory {
    var counts: MutableMap<String, Int> // declared, never made
}

fun main() {
    val inv = Inventory()
    println("apples: ${inv.counts["apple"] ?: 0}")
    inv.counts["apple"] = 3
    println("apples: ${inv.counts["apple"]}")
}
