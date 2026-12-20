// Default values and named arguments.
fun greet(name: String, greeting: String = "Hello", excited: Boolean = false): String =
    "$greeting, $name" + if (excited) "!" else ""

fun main() {
    println(greet("ana"))
    println(greet("bo", excited = true))
}
