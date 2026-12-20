import java.lang.management.ManagementFactory
import java.util.logging.Level
import java.util.logging.Logger

fun main() {
    val log = Logger.getLogger("shop") // INFO and above: debug (FINE) is off
    val bean = ManagementFactory.getThreadMXBean() as com.sun.management.ThreadMXBean
    val thread = Thread.currentThread().threadId()
    val orders = IntArray(1000) { 1000 + it }

    var before = bean.getThreadAllocatedBytes(thread)
    for (id in orders) log.log(Level.FINE, "processing order {0}", id) // id is boxed to an Integer
    var perOrder = (bean.getThreadAllocatedBytes(thread) - before) / orders.size
    println("boxed argument, 16 bytes or more per order: ${perOrder >= 16}")

    before = bean.getThreadAllocatedBytes(thread)
    for (id in orders) log.fine("processing order $id") // the template is built first
    perOrder = (bean.getThreadAllocatedBytes(thread) - before) / orders.size
    println("string template, 16 bytes or more per order: ${perOrder >= 16}")
}
