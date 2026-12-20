import java.io.File
import java.io.FileNotFoundException

fun loadConfig(path: String): ByteArray = File(path).readBytes() // throws FileNotFoundException

fun main() {
    try {
        val data = loadConfig("app.json")
        println("config: ${data.size} bytes")
    } catch (e: FileNotFoundException) {
        println("no config file, using defaults")
    }
}
