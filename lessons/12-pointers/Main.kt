// No pointers to variables: wrap the number in an object the function can change.
class Box(var n: Int)

fun double(b: Box) {
    b.n *= 2
}

fun main() {
    val x = Box(21)
    println("x: ${x.n}")
    x.n = 22
    println("x after x.n = 22: ${x.n}")

    double(x)
    println("x after double(x): ${x.n}")

    val none: Box? = null
    println("none == null: ${none == null}")
}
