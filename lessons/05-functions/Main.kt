fun divmod(a: Int, b: Int): Pair<Int, Int> = Pair(a / b, a % b)

fun sum(vararg nums: Int): Int = nums.sum()

fun counter(): () -> Int {
    var count = 0
    return { ++count }
}

fun main() {
    val (q, r) = divmod(17, 5)
    println("17 / 5: $q remainder $r")

    println("sum: ${sum(1, 2, 3)} ${sum()}")
    val nums = intArrayOf(4, 5, 6)
    println("sum of a slice: ${sum(*nums)}")

    val shout: (String) -> String = String::uppercase // a function is a value
    println("shout: ${shout("go")}")

    val next = counter()
    next()
    next()
    println("count: ${next()}")
}
