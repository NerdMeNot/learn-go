import java.io.File
import java.io.FileNotFoundException
import kotlin.io.path.createTempDirectory

// kotlin.test and JUnit need libraries on the class path; check() stands in here.
fun loadConfig(path: File): Map<String, String> =
    path.readLines().map { it.trim() }.filter { it.isNotEmpty() && !it.startsWith("#") }.associate {
        val i = it.indexOf('=')
        require(i >= 0) { "$path: no = in $it" }
        it.substring(0, i).trim() to it.substring(i + 1).trim()
    }

fun main() {
    val dir = createTempDirectory("app-").toFile()
    try {
        val conf = File(dir, "app.conf")
        conf.writeText("# shop settings\nport = 8080\nname = shop\n")
        check(loadConfig(conf) == mapOf("port" to "8080", "name" to "shop"))
        println("ok: loads a config")
        try { loadConfig(File(dir, "missing.conf")); error("no error") }
        catch (e: FileNotFoundException) { println("ok: missing file") }
    } finally {
        dir.deleteRecursively()
    }
}
