data class Point(val x: Int, val y: Int)

fun main() {
    val p = Point(3, 4)
    println("$p ${p::class.simpleName}")
    println("[%5.1f] [%-5s] [%05d] \"%s\"".format(3.14159, "go", 42, "hi"))

    val parts = "ana, 30 ,  Lisbon".split(",").map { it.trim() }
    println("${parts.size} ${parts.joinToString("|")}")

    val age = parts[1].toInt()
    println("age: ${age + 1} null")

    println("error: ${"thirty".toIntOrNull()}") // or toInt(), which throws

    println(buildString { for (i in 0 until 3) append("$i;") })
}
