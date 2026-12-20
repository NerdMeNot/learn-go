import java.lang.management.ManagementFactory

// The same measurement on the JVM: allocate a Point per call and throw it away, after the
// JIT has compiled the loop. HotSpot's escape analysis can remove an allocation that never escapes.
data class Point(val x: Int, val y: Int)

fun newPoint(x: Int, y: Int) = Point(x, y)

fun allocated(): Long =
    (ManagementFactory.getThreadMXBean() as com.sun.management.ThreadMXBean).currentThreadAllocatedBytes

fun loop(n: Int): Long {
    var sum = 0L
    for (i in 0 until n) sum += newPoint(i, 2).x
    return sum
}

fun main() {
    repeat(20) { loop(1_000_000) } // let the JIT compile it
    val before = allocated()
    loop(1_000_000)
    println("bytes allocated per newPoint, rounded: " + Math.round((allocated() - before) / 1_000_000.0))
}
