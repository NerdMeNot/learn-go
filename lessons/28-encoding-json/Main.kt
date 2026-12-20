data class User(val name: String, val age: Int, val tags: List<String>)

// Kotlin's standard library has no JSON; projects add kotlinx.serialization (a
// compiler plugin and a library) or a Java library. This writes the JSON by hand.
fun toJson(u: User): String =
    """{"name":"${u.name}","age":${u.age},"tags":[${u.tags.joinToString(",") { "\"$it\"" }}]}"""

fun main() {
    var u = User("Ana", 30, listOf("admin", "dev"))
    println("decoded: $u (built by hand: no parser in the standard library)")
    println("next year: ${u.age + 1}")

    u = u.copy(age = u.age + 1)
    println("encoded: ${toJson(u)}")
}
