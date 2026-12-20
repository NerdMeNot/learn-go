import java.time.LocalDate
import java.time.ZoneOffset
import java.time.ZonedDateTime
import java.time.format.DateTimeFormatter
import kotlin.time.Duration.Companion.seconds
import kotlin.time.toJavaDuration
import kotlin.time.toKotlinDuration

fun main() {
    val start = ZonedDateTime.of(2026, 11, 28, 15, 30, 0, 0, ZoneOffset.UTC)
    val timeout = 90.seconds
    println("timeout: $timeout")

    val end = start.plus(timeout.toJavaDuration())
    println("end: " + end.format(DateTimeFormatter.ofPattern("yyyy-MM-dd HH:mm:ss")))
    println("RFC 3339: " + end.format(DateTimeFormatter.ISO_OFFSET_DATE_TIME))

    val xmas = LocalDate.parse("2026-12-25").atStartOfDay(ZoneOffset.UTC)
    println("until Christmas: " + java.time.Duration.between(start, xmas).toKotlinDuration())
    println("before? " + start.isBefore(xmas))
}
