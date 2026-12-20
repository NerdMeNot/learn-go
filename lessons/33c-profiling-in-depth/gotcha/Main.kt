import java.nio.file.Files
import jdk.jfr.Configuration
import jdk.jfr.Recording
import jdk.jfr.consumer.RecordingFile

// JFR's default settings record jdk.JavaMonitorEnter, a thread waiting to enter a
// synchronized block, for any wait over 20 ms. Nothing else needs switching on.
val lock = Any()

fun main() {
    val file = Files.createTempFile("locks", ".jfr")
    Recording(Configuration.getConfiguration("default")).use { r ->
        r.start()
        val other: Thread
        synchronized(lock) {
            other = Thread.ofPlatform().start { synchronized(lock) { } } // waits for us
            Thread.sleep(50)
        }
        other.join()
        r.stop()
        r.dump(file)
    }
    val waits = RecordingFile.readAllEvents(file).count { it.eventType.name == "jdk.JavaMonitorEnter" }
    println("lock waits recorded: ${if (waits > 0) "yes" else "no"}")
}
