fun numbers() = sequence {
    try {
        for (i in 1..3) {
            println("generator: yielding $i")
            yield(i)
        }
    } finally {
        println("generator: cleanup")
    }
}

fun main() {
    val g = numbers()
    for (n in g) {
        println("loop got $n")
        if (n == 2) break
    }
    println("after the loop")
    println("second loop over the same sequence:")
    for (n in g) {
        println("loop got $n")
        if (n == 1) break
    }
    println("end of program")
}
