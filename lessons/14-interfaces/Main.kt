import kotlin.math.PI

interface Shape {
    fun area(): Double
}

// Kotlin needs ": Shape" written on each type.
data class Rect(val w: Double, val h: Double) : Shape {
    override fun area() = w * h
}

data class Circle(val r: Double) : Shape {
    override fun area() = PI * r * r
}

fun total(shapes: List<Shape>) = shapes.sumOf { it.area() }

fun main() {
    val shapes = listOf(Rect(3.0, 4.0), Circle(1.0))
    for (s in shapes) {
        println("area: %.2f".format(s.area()))
    }
    println("total: %.2f".format(total(shapes)))
}
