import java.io.File

fun rssMB() = File("/proc/self/statm").readText().split(" ")[1].toLong() * 4096 shr 20
fun size(mb: Long) = if (mb < 50) "under 50 MB" else "150 MB or more"

var cache: Array<ByteArray>? = null

fun main() {
    cache = Array(200_000) { i -> ByteArray(1024) { i.toByte() } } // a 200 MB spike
    println("during the spike, RSS: ${size(rssMB())}")
    cache = null
    System.gc() // a full collection with G1, the default collector
    println("after dropping it, RSS: ${size(rssMB())}")
    println("heap the JVM has committed: ${size(Runtime.getRuntime().totalMemory() shr 20)}")
}
