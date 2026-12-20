// describe() calls sound(), and the subclass's override is the one that runs.
open class Animal {
    open fun sound() = "..."
    fun describe() = "it says " + sound()
}

class Dog : Animal() {
    override fun sound() = "woof"
}

fun main() {
    val d = Dog()
    println(d.sound())
    println(d.describe())
}
