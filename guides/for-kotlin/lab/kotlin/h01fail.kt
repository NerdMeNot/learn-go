// Reading the property straight off a User? does not compile.
data class User(val name: String)

fun find(id: Int): User? = if (id == 1) User("ana") else null

fun main() {
    val u = find(2)
    println("hello, " + u.name)
}
