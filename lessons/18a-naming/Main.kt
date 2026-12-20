const val MAX_OWNER_LEN = 20 // const val in SCREAMING_SNAKE_CASE

class AccountNotFoundException(message: String) : RuntimeException(message)

class Account(val id: Int) {
    var owner: String = "" // a property: callers write a.owner, Kotlin calls getOwner()
        private set

    fun changeOwner(name: String) {
        require(name.toByteArray().size <= MAX_OWNER_LEN) { "owner \"$name\": longer than $MAX_OWNER_LEN bytes" }
        owner = name
    }
}

class Store {
    private val byId = mutableMapOf(7 to Account(7))

    fun find(id: Int): Account = byId[id] ?: throw AccountNotFoundException("find $id: account not found")
}

fun main() {
    val s = Store()
    val a = s.find(7)
    a.changeOwner("Ana")
    println("owner: ${a.owner}")
    try {
        a.changeOwner("Anastasia Konstantinova")
    } catch (e: IllegalArgumentException) {
        println("too long: ${e.message}")
    }
    try {
        s.find(8)
    } catch (e: AccountNotFoundException) {
        println("error: ${e.message}")
        println("not found? ${e is AccountNotFoundException}")
    }
}
