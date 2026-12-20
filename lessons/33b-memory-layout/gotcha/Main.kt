fun load(i: Int) = ByteArray(1 shl 20) { i.toByte() } // a 1 MiB file, read whole

fun header(i: Int) = load(i).copyOfRange(0, 64) // a copy of the 64 bytes

fun main() {
    val headers = List(100) { header(it) }
    System.gc()
    val rt = Runtime.getRuntime()
    val mb = (rt.totalMemory() - rt.freeMemory()) shr 20
    println("headers kept: ${headers.size} x ${headers[0].size} bytes")
    println("heap in use after System.gc(), under 10 MB: ${mb < 10}")
}
