// A value class wraps one value, like Go's `type Celsius float64`.
@JvmInline
value class Celsius(val degrees: Double) {
    fun fahrenheit(): Double = degrees * 9 / 5 + 32
}

class Counter(val name: String) {
    var n = 0
        private set
    fun describe() = "$name=$n"
    fun add(k: Int) { n += k } // this is always a reference to the object
}

fun main() {
    val boiling = Celsius(100.0)
    println("boiling: ${boiling.fahrenheit().toInt()}")

    val c = Counter("visits")
    c.add(2)
    c.add(3)
    println("counter: ${c.describe()}")
}
