// A when over a sealed interface must cover every subtype.
sealed interface Shape
data class Circle(val r: Double) : Shape
data class Square(val side: Double) : Shape
data class Triangle(val base: Double, val height: Double) : Shape

fun area(s: Shape): Double = when (s) {
    is Circle -> 3 * s.r * s.r
    is Square -> s.side * s.side
    is Triangle -> s.base * s.height / 2
}

fun main() {
    for (s in listOf(Circle(1.0), Square(2.0), Triangle(4.0, 3.0))) {
        println("${s::class.simpleName} ${area(s)}")
    }
}
