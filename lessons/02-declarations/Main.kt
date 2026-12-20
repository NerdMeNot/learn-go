fun main() {
    var count: Int = 0 // a local must be given a value before it is read
    val name = "Ada"
    val city = "London"

    var x = 1
    var y = 2
    x = y.also { y = x } // no multiple assignment: the usual idiom for a swap

    count = count + 1
    println("count: $count")
    println("name: $name city: $city")
    println("x: $x y: $y")
}
