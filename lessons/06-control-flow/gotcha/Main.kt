fun main() {
    val commands = listOf("add", "add", "quit", "add")
    var added = 0
    for (cmd in commands) {
        when (cmd) {
            "add" -> added++
            "quit" -> {
                println("quitting")
                break // stop reading commands
            }
        }
    }
    println("added: $added")
}
