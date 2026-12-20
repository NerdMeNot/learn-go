import kotlin.system.exitProcess

class Celsius(private val value: Double) {
    override fun toString() = "$this°C"
}

fun main() {
    val t = Celsius(21.5)
    try {
        println("now: $t")
    } catch (e: StackOverflowError) { // caught only to print one line instead of the whole trace
        println(e)
        exitProcess(1)
    }
}
