// Nominal: a class fits only if it declares `: LineWriter`.
fun interface LineWriter {
    fun writeString(s: String)
}

fun report(w: LineWriter, items: List<String>) {
    items.forEachIndexed { i, item -> w.writeString("${i + 1}. $item\n") }
}

class StdoutWriter : LineWriter {
    override fun writeString(s: String) = print(s)
}

fun main() {
    val items = listOf("plug", "socket")

    report(StdoutWriter(), items)

    // StringBuilder cannot be made a LineWriter; a lambda adapts it
    // (a `fun interface` has one method, so a lambda can stand in for it).
    val sb = StringBuilder()
    report({ s -> sb.append(s) }, items)
    println("StringBuilder holds \"${sb.toString().replace("\n", "\\n")}\"")
}
