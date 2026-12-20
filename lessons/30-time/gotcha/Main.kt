import java.time.LocalDateTime
import java.time.format.DateTimeFormatter

// hh is the 12-hour clock; HH is the 24-hour one.
val STAMP: DateTimeFormatter = DateTimeFormatter.ofPattern("yyyy-MM-dd hh:mm:ss")

fun main() {
    val opened = LocalDateTime.of(2026, 11, 28, 9, 15)
    val closed = LocalDateTime.of(2026, 11, 28, 15, 30)
    println("opened: " + opened.format(STAMP))
    println("closed: " + closed.format(STAMP))
}
