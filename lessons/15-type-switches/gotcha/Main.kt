fun main() {
    // Kotlin's standard library has no JSON parser. This map holds what a
    // decoder that reads every number as a double, as Go's does, would give.
    val data: Map<String, Any> = mapOf("name" to "Ana", "age" to 30.0)

    val name = data["name"] as String
    val age = data["age"] as Int
    println("$name next year: ${age + 1}")
}
