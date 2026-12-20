// kotlin.test needs a test library on the class path; check() stands in here.
fun slug(title: String): String =
    Regex("[\\p{L}\\p{N}]+").findAll(title.lowercase()).joinToString("-") { it.value }

fun main() {
    val cases = listOf(
        Triple("simple", "Hello, World!", "hello-world"),
        Triple("extra spaces", "  Go   testing  ", "go-testing"),
        Triple("accents", "Café Crème", "café-crème"),
        Triple("empty", "", ""),
    )
    for ((name, given, want) in cases) {
        val got = slug(given)
        check(got == want) { "$name: got $got, want $want" }
        println("ok: $name")
    }
}
