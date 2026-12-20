enum class Role { ADMIN, EDITOR, VIEWER }

class User(val name: String) {
    var role: Role // the role is set later, after sign-up
}

fun main() {
    val u = User("guest")
    if (u.role == Role.ADMIN) {
        println("${u.name} can delete everything")
    } else {
        println("${u.name} has limited access")
    }
}
