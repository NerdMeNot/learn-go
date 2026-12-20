// MockK is the usual tool (mockk(), verify { }); it needs a library, so the spy is an object here.
fun interface Mailer {
    fun send(to: String, subject: String)
}

fun welcome(mailer: Mailer, users: List<String>) = users.forEach { mailer.send(it, "Welcome!") }

fun main() {
    val sent = mutableListOf<String>()
    welcome({ to, _ -> sent += to }, listOf("ana@example.com", "bo@example.com"))
    check(sent == listOf("ana@example.com", "bo@example.com")) { "sent $sent" }
    println("ok: sent to $sent")
}
