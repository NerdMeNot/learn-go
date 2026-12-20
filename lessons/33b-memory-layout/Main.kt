import java.lang.management.ManagementFactory

// Kotlin classes are JVM objects: the JVM lays out their fields, not the source order.
class Loose(var active: Boolean = false, var id: Long = 0, var admin: Boolean = false)
class Tight(var id: Long = 0, var active: Boolean = false, var admin: Boolean = false)

val keep = arrayOfNulls<Any>(100_000)

fun bytesPerObject(makeMany: () -> Unit): Long {
    val bean = ManagementFactory.getThreadMXBean() as com.sun.management.ThreadMXBean
    val id = Thread.currentThread().threadId()
    val before = bean.getThreadAllocatedBytes(id)
    makeMany()
    return (bean.getThreadAllocatedBytes(id) - before) / keep.size
}

fun main() {
    val loose = bytesPerObject { for (i in keep.indices) keep[i] = Loose() }
    val tight = bytesPerObject { for (i in keep.indices) keep[i] = Tight() }
    println("Loose: $loose bytes per object")
    println("Tight: $tight bytes per object")
    println("same size, whatever the field order: ${loose == tight}")
}
