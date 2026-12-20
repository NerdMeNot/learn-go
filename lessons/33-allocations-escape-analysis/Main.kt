import java.lang.management.ManagementFactory

data class Point(val x: Int, val y: Int)

fun newPoint(x: Int, y: Int) = Point(x, y)

var kept: Point? = null // outlives every call
var n = 7

// Bytes this thread allocated while running the task `calls` times.
fun bytesPerCall(calls: Int, task: () -> Unit): Long {
    val bean = ManagementFactory.getThreadMXBean() as com.sun.management.ThreadMXBean
    val id = Thread.currentThread().threadId()
    val before = bean.getThreadAllocatedBytes(id)
    repeat(calls) { task() }
    return (bean.getThreadAllocatedBytes(id) - before) / calls
}

fun main() {
    val used = { val p = newPoint(n, n); n = p.x + p.y - n }
    val stored = { kept = newPoint(n, n) }
    println("bytes allocated per call:")
    println("  first 1,000 calls, used and dropped, 24 or more: ${bytesPerCall(1_000, used) >= 24}")
    bytesPerCall(10_000_000, used) // give the JIT time to compile the loop
    bytesPerCall(10_000_000, stored)
    println("  after JIT, used and dropped, under 1: ${bytesPerCall(10_000_000, used) < 1}")
    println("  after JIT, stored in a property:     ${bytesPerCall(10_000_000, stored)}")
}
