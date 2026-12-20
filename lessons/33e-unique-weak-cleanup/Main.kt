import java.util.Collections
import java.util.IdentityHashMap

fun distinctObjects(xs: List<String>): Int {
    val seen = Collections.newSetFromMap(IdentityHashMap<String, Boolean>())
    seen.addAll(xs)
    return seen.size
}

fun main() {
    val countries = listOf("Germany", "Netherlands", "United Kingdom")
    val n = 1_000_000
    val plain = List(n) { String(countries[it % 3].toCharArray()) } // a fresh copy each
    println("string objects, plain:    ${distinctObjects(plain)}")
    val interned = plain.map { it.intern() } // the JVM's one canonical copy
    println("string objects, interned: ${distinctObjects(interned)}")
    println("same country, same object: ${interned[0] === interned[3]}")
}
