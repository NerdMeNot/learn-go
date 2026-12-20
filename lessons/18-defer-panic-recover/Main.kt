fun process(name: String, data: ByteArray): String? {
    println("open $name")
    try {
        println("lock")
        try {
            println("fourth byte: ${data[3]}")
        } finally {
            println("unlock")
        }
    } catch (e: ArrayIndexOutOfBoundsException) {
        return "process $name: caught: ${e.message}"
    } finally {
        println("close $name")
    }
    return null
}

fun main() {
    println("result: ${process("good.gif", "GIF89a".toByteArray())}")
    println("result: ${process("bad.gif", "GI".toByteArray())}")
}
