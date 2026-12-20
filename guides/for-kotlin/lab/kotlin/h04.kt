// A variable holds a reference; copy() is how you ask for a copy.
data class User(val name: String, var age: Int)

fun main() {
    val ana = User("ana", 30)
    val other = ana
    other.age = 99
    println("${ana.age} ${other.age}")

    val team = listOf(ana.copy(age = 30))
    for (u in team) {
        u.age++
    }
    println(team[0].age)
}
