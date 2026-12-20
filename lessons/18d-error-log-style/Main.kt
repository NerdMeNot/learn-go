import java.io.File
import java.io.FileNotFoundException
import java.util.logging.Logger

fun loadConfig(path: String): ByteArray = File(path).readBytes()

fun main() {
    // java.util.logging prints a date line by default; this keeps one plain line.
    System.setProperty("java.util.logging.SimpleFormatter.format", "level=%4\$s msg=%5\$s%n")
    val log = Logger.getLogger("main")
    val data = try {
        loadConfig("app.json")
    } catch (e: FileNotFoundException) {
        log.warning("using default config err=\"load config: ${e.message}\"")
        "{}".toByteArray()
    }
    log.info("started config_bytes=${data.size} port=8080")
}
