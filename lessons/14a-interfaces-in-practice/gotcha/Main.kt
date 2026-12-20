interface Writer { fun write(s: String) }
interface Flusher { fun flush() }

class Response : Writer, Flusher {
    val body = StringBuilder()
    var flushed = false
    override fun write(s: String) { body.append(s) }
    override fun flush() { flushed = true }
}

// Wraps a Writer to remember the status code. `by w` delegates every
// Writer method to w, and only Writer's methods.
class StatusRecorder(w: Writer) : Writer by w {
    var status = 200
    fun writeHeader(code: Int) { status = code }
}

fun events(w: Writer) {
    w.write("event: 1\n")
    if (w is Flusher) w.flush()
}

fun logStatus(handler: (Writer) -> Unit): (Writer) -> Unit = { w ->
    val rec = StatusRecorder(w)
    handler(rec)
    println("status: ${rec.status}")
}

fun main() {
    val w = Response()
    logStatus(::events)(w)
    println("flushed: ${w.flushed}")
}
