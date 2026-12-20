import java.io.File

fun main() {
    File("app.log").writeText("start\n" + "x".repeat(100_000) + "\nend\n")

    var lines = 0
    File("app.log").forEachLine { lines++ }
    println("lines: $lines")
}
