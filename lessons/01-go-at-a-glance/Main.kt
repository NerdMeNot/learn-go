fun greet(name: String): String {
    return "Hello, " + name + "!"
}

fun divide(a: Int, b: Int): Pair<Int, Int> = Pair(a / b, a % b)

fun main() {
    println(greet("Ada"))

    var total = 0
    for (n in 1..4) {
        total += n
    }
    println("total: $total")

    val (q, r) = divide(17, 5)
    println("17 / 5 = $q remainder $r")

    val names = listOf("Ada", "Grace")
    for ((i, name) in names.withIndex()) {
        if (i > 0) {
            println("then $name")
        } else {
            println("first $name")
        }
    }
}
