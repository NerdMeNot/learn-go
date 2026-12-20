import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking

suspend fun saveReport(total: Int) {
    delay(50) // stands in for slow work
    println("saved report: total $total")
}

fun main() = runBlocking {
    val total = listOf(3, 4, 5).sum()
    launch { saveReport(total) } // save in the background
    println("total: $total")
}
