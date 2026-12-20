import java.lang.management.ManagementFactory

// The same constructor with its bookkeeping in a finally block. On the JVM, the JIT
// still inlines it once it is hot, and escape analysis removes the Point.
data class Point(val x: Int, val y: Int)

var made = 0

fun newPoint(x: Int, y: Int): Point {
    try {
        return Point(x, y)
    } finally {
        made++
    }
}

fun loop(n: Int): Long {
    var sum = 0L
    for (i in 0 until n) {
        val p = newPoint(i, 2)
        sum += p.x + p.y
    }
    return sum
}

fun main() {
    val bean = ManagementFactory.getThreadMXBean() as com.sun.management.ThreadMXBean
    var sink = 0L
    repeat(200) { sink += loop(100_000) } // warm up the JIT
    val before = bean.currentThreadAllocatedBytes
    sink += loop(1_000_000)
    val perCall = (bean.currentThreadAllocatedBytes - before) / 1_000_000
    println("bytes allocated per newPoint after warm-up: $perCall (sink ${sink > 0})")
}
