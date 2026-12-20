// An extension function adds a method to a type you did not write.
fun String.shout() = uppercase() + "!"

fun main() {
    println("hello".shout())
}
