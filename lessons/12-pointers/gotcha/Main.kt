data class User(val name: String, val age: Int)

fun find(users: List<User>, name: String): User? = users.find { it.name == name }

fun main() {
    val users = listOf(User("ana", 30), User("bo", 25))
    println("ana is " + find(users, "ana").age)
    println("cy is " + find(users, "cy").age)
}
