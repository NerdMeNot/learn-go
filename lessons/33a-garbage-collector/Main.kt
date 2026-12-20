import java.lang.management.ManagementFactory

var sink: ByteArray? = null

fun main() {
    repeat(400_000) { sink = ByteArray(1024) } // 400 MB of short-lived garbage
    for (gc in ManagementFactory.getGarbageCollectorMXBeans()) {
        println("${gc.name}, ran: ${gc.collectionCount > 0}")
    }
}
