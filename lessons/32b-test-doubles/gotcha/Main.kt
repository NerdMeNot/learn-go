interface Mailer {
    fun send(to: String, subject: String)
}

class SpyMailer : Mailer {
    val sent = mutableListOf<String>()
    override fun send(to: String, subject: String) {
        sent += to
    }
}

fun welcome(m: Mailer, users: List<String>) = users.forEach { m.send(it, "Welcome!") }

fun main() {
    val spy = SpyMailer()
    welcome(spy, listOf("ana@example.com", "bo@example.com"))
    println("mails sent: ${spy.sent.size}")
}
