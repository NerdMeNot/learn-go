// Top-level properties of a file are set in the order they are written,
// when the file's class is first used.
fun trace(name: String, v: Int): Int {
    println("set $name = $v")
    return v
}

val base = trace("base", 21)
val total = trace("total", base * 2)

object Setup {
    // An init block runs when the object is first used.
    init {
        println("init: total is $total")
    }

    fun ready() {}
}

fun main() {
    Setup.ready()
    println("main: total is $total")
}
