data class Invoice(val id: String, val amount: Int, val paid: Boolean) {
    fun isPaid(): Boolean = paid
}

fun main() {
    val invoices = listOf(
        Invoice("INV-1", 120, true),
        Invoice("INV-2", 80, false),
        Invoice("INV-3", 230, true),
    )

    // Invoice::isPaid is a function reference; map and fold are generic functions.
    val paid = invoices.filter(Invoice::isPaid).map { it.amount }.fold(0) { sum, n -> sum + n }
    println("paid total: $paid")

    val ids = invoices.map(Invoice::id)
    println("ids: $ids (${ids::class.simpleName})")
}
