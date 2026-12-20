data class Player(val name: String, val score: Int)

fun main() {
    val players = mutableListOf(Player("cy", 70), Player("ana", 90), Player("bo", 70), Player("di", 85))
    // Highest score first; equal scores by name.
    players.sortWith(compareByDescending<Player> { it.score }.thenBy { it.name })
    println("ranked: $players")

    val scores = mutableListOf(70, 90, 70, 85)
    scores.sort()
    println("sorted: $scores")
    val i = scores.binarySearch(85)
    println("85 at index $i ${i >= 0}")
    println("has 100? ${100 in scores}")
    println("min, max: ${scores.min()} ${scores.max()}")
    println("unique: ${scores.distinct()}")

    val ages = mapOf("cy" to 41, "ana" to 30, "bo" to 25)
    println("keys: ${ages.keys.sorted()}")
}
