import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.delay
import kotlinx.coroutines.runBlocking

// Stands in for slow work, such as fetching a page.
suspend fun wordCount(text: String): Int {
    delay(50) // suspends the coroutine; the thread is free for the others
    return text.split(Regex("\\s+")).size
}

fun main() = runBlocking {
    val pages = listOf("go is fun", "goroutines are cheap", "a channel connects goroutines")
    val counts = pages.map { page -> async { wordCount(page) } } // start all three
        .awaitAll() // then wait for every result, in page order

    counts.forEachIndexed { i, n -> println("page $i: $n words") }
}
