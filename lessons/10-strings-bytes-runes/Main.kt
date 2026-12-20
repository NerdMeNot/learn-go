fun main() {
    val s = "héllo, 世界"
    println("bytes: ${s.toByteArray().size}")
    println("characters: ${s.codePointCount(0, s.length)}")
    println("upper: ${s.uppercase()}")
    println("has 世界: ${"世界" in s}")

    "hé世".forEachIndexed { i, c -> println("at $i: $c") } // i counts UTF-16 units

    val built = buildString {
        for (n in 0 until 3) append("$n;")
    }
    println("built: $built")
}
