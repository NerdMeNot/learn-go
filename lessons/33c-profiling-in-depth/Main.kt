import java.nio.file.Files
import jdk.jfr.Configuration
import jdk.jfr.Recording
import jdk.jfr.consumer.RecordingFile

// Kotlin on the JVM uses JDK Flight Recorder: the "profile" settings sample stacks as
// jdk.ExecutionSample events; the program records itself and reads the file back.
fun isPrime(n: Int): Boolean {
    var d = 2
    while (d * d <= n) {
        if (n % d == 0) return false
        d++
    }
    return n >= 2
}

fun countPrimes(limit: Int): Int = (0 until limit).count { isPrime(it) }

fun main() {
    val file = Files.createTempFile("cpu", ".jfr")
    val primes: Int
    Recording(Configuration.getConfiguration("profile")).use { r ->
        r.start()
        primes = countPrimes(12_000_000)
        r.stop()
        r.dump(file)
    }
    println("primes below 12,000,000: $primes")

    val tops = RecordingFile.readAllEvents(file)
        .filter { it.eventType.name == "jdk.ExecutionSample" && it.stackTrace != null }
        .map { it.stackTrace.frames[0].method.name }
    val (name, n) = tops.groupingBy { it }.eachCount().maxBy { it.value }
    println("hottest function: $name")
    println("more than 80% of the samples: ${n > 0.8 * tops.size}")
}
