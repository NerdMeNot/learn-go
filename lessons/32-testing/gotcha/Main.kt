fun words(s: String): List<String> = s.split(Regex("\\s+")).filter { it.isNotEmpty() }.map { it.lowercase() }

fun main() {
    for ((given, want) in listOf("Go Test" to listOf("go", "test"), "" to emptyList())) {
        val got = words(given)
        println("words(\"$given\") = $got, want $want: same? ${got == want}")
    }
}
