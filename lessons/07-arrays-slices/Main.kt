fun main() {
    val week = IntArray(7) // fixed length, but not part of the type
    week[0] = 3
    println("week: ${week.contentToString()} len: ${week.size}")

    val scores = mutableListOf(90, 85, 77)
    scores.add(60)
    println("scores: $scores len: ${scores.size}")
    println("first two: ${scores.subList(0, 2)}")
    println("last: ${scores.last()}")

    var total = 0
    for (s in scores) {
        total += s
    }
    println("total: $total")
}
