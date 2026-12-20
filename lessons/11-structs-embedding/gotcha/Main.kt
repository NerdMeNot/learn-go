data class User(val name: String, var active: Boolean = false)

fun main() {
    val users = listOf(User("ana"), User("bo"))
    for (u in users) {
        u.active = true
    }
    println(users)
}
