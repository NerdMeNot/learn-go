import java.lang.ref.Cleaner
import java.util.concurrent.atomic.AtomicInteger

data class Handle(val name: String)

val registry = HashMap<String, Handle>() // every open handle, for a debug page
val cleaner: Cleaner = Cleaner.create()
val cleaned = AtomicInteger()

fun open(name: String): Handle {
    val h = Handle(name)
    registry[name] = h
    cleaner.register(h) { cleaned.incrementAndGet() } // runs when h is unreachable
    return h
}

fun main() {
    for (name in listOf("a", "b", "c")) open(name) // used and dropped at once
    repeat(5) {
        if (cleaned.get() < 3) {
            System.gc()
            Thread.sleep(20)
        }
    }
    println("handles cleaned up: ${cleaned.get()} of 3")
    println("still in the registry: ${registry.size}")
}
