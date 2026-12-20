// The same when with the Triangle branch left out.
sealed interface Shape
data class Circle(val r: Double) : Shape
data class Square(val side: Double) : Shape
data class Triangle(val base: Double, val height: Double) : Shape

fun area(s: Shape): Double = when (s) {
    is Circle -> 3 * s.r * s.r
    is Square -> s.side * s.side
}

fun main() {
    println(area(Triangle(4.0, 3.0)))
}
