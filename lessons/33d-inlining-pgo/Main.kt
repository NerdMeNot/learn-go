// Kotlin on the JVM: HotSpot inlines while the program runs, once a method is hot.
// -XX:+PrintInlining (a diagnostic flag) prints each decision; a child JVM runs with it.
data class Point(val x: Int, val y: Int)

fun newPoint(x: Int, y: Int) = Point(x, y)

fun loop(n: Int): Long {
    var sum = 0L
    for (i in 0 until n) {
        val p = newPoint(i, 2)
        sum += p.x + p.y
    }
    return sum
}

fun main(args: Array<String>) {
    if (args.isNotEmpty()) {
        var total = 0L
        repeat(200) { total += loop(100_000) } // hot, so the JIT compiles it
        println(total)
        return
    }
    val child = ProcessBuilder("java", "-XX:+UnlockDiagnosticVMOptions", "-XX:+PrintInlining",
        "-cp", System.getProperty("java.class.path"), "MainKt", "child").redirectErrorStream(true).start()
    val inlined = child.inputStream.bufferedReader().useLines { lines ->
        lines.any { it.contains("MainKt::newPoint") && it.contains("inline (hot)") }
    }
    child.waitFor()
    println("HotSpot inlined newPoint: $inlined")
}
