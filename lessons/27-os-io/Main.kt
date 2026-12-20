import java.io.File
import java.io.FileNotFoundException

fun main() {
    File("notes.txt").writeText("buy milk\ncall ana\n\nfix bike\n")

    val data = File("notes.txt").readBytes() // the whole file at once
    println("${data.size} bytes, ${data.count { it == '\n'.code.toByte() }} lines")

    File("notes.txt").useLines { lines -> // or a line at a time
        lines.forEachIndexed { i, line -> if (line.isNotEmpty()) println("${i + 1}: $line") }
    }

    try {
        File("missing.txt").readText()
    } catch (e: FileNotFoundException) {
        println(e.message)
        println("does not exist? true")
    }
}
