fun main() {
    // Kotlin's standard library has no JSON parser; the same values, built by hand.
    val tags: List<Any> = listOf("go", "web", "go", listOf("a", "b"))
    println("tags: ${tags.size}")
    println("unique: ${tags.distinct()}")
}
