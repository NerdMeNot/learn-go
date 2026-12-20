fun process(items: List<String>) {
    var count = 0
    try {
        for (item in items) {
            println("item: $item")
            count++
        }
    } finally {
        println("processed $count items")
    }
}

fun main() {
    process(listOf("a", "b", "c"))
}
