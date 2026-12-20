import kotlin.time.measureTime

// Kotlin has no benchmark runner in its standard library (kotlinx-benchmark, built on JMH,
// is the usual one); measureTime around a warmed-up loop stands in.
val text = "the quick brown fox jumps over the lazy dog\n".repeat(100)

fun countFields(s: String): Int = s.split(Regex("\\s+")).count { it.isNotEmpty() }

fun countWords(s: String): Int {
    var n = 0
    var inWord = false
    for (c in s) {
        val space = c == ' ' || c == '\n' || c == '\t'
        if (!space && !inWord) n++
        inWord = !space
    }
    return n
}

fun main() {
    for ((name, f) in listOf("countFields" to ::countFields, "countWords" to ::countWords)) {
        val runs = 20000
        var sink = 0L
        repeat(runs) { sink += f(text) } // warm-up for the JIT
        val took = measureTime { repeat(runs) { sink += f(text) } }
        println("$name: ${took.inWholeNanoseconds / runs} ns per call ($runs runs, sink $sink)")
    }
}
