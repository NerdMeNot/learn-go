const val GREETING = "hello"
const val MAX_RETRIES = 3

enum class Weekday { SUNDAY, MONDAY, TUESDAY }

const val KB = 1 shl 10
const val MB = 1 shl 20
const val GB = 1 shl 30

fun main() {
    println("$GREETING - retries: $MAX_RETRIES")
    println("Sunday: ${Weekday.SUNDAY.ordinal} Tuesday: ${Weekday.TUESDAY.ordinal}")
    println("KB: $KB MB: $MB GB: $GB")
}
