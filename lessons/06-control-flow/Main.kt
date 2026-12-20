fun main() {
    for (i in 0 until 3) {
        print("$i ")
    }
    println()

    var n = 1
    while (n < 100) {
        n *= 3
    }
    println("n: $n")

    for ((i, word) in listOf("go", "is", "fun").withIndex()) {
        println("$i $word")
    }

    val size = "gopher".length
    if (size > 5) {
        println("long word: $size")
    }

    for (day in listOf("sat", "mon")) {
        when (day) {
            "sat", "sun" -> println("$day weekend")
            else -> println("$day weekday")
        }
    }
}
