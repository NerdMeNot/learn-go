class Temp(private val celsius: Double) {
    // Go's name for this method. Kotlin requires `override` to replace toString.
    override fun String(): String = "%.1f°C".format(celsius)
}

fun main() {
    val t = Temp(21.5)
    println("temperature: $t")
}
