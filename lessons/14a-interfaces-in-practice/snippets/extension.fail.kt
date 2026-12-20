interface LineWriter {
    fun writeString(s: String)
}

// An extension function gives StringBuilder the method...
fun StringBuilder.writeString(s: String) { append(s) }

fun report(w: LineWriter) = w.writeString("1. plug\n")

fun main() {
    val sb = StringBuilder()
    sb.writeString("an extension function works\n")
    report(sb) // ...but not the interface
}
