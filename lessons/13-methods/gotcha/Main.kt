class Cart {
    var items = 0
    var total = 0

    fun add(price: Int) {
        items++
        total += price
    }
}

fun main() {
    val cart = Cart()
    cart.add(12)
    cart.add(3)
    println("items: ${cart.items} total: ${cart.total}")
}
