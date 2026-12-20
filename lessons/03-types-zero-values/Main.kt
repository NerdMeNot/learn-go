// Every property and local must be given a value; there are no default values to read.
fun main() {
    val count = 0
    val price = 0.0
    val name = ""
    val done = false
    println("count=$count price=$price name=\"$name\" done=$done")

    val n = 7
    val half = n.toDouble() / 2 // conversions are explicit, as in Go
    println("half: $half")
    println("back to int: ${half.toInt()}")
    println("as text: " + n.toString() + " items")
}
