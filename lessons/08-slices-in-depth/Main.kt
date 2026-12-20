fun main() {
    val queue = mutableListOf<String>()
    queue.addAll(listOf("a", "b", "c"))
    println("queue: $queue len: ${queue.size}")

    val next = queue.removeFirst() // drop the first element
    println("next: $next rest: $queue")

    val more = listOf("d", "e")
    queue.addAll(more)
    println("queue: $queue")

    val backup = queue.toMutableList()
    queue[0] = "B"
    println("queue: $queue backup: $backup")

    queue.removeAt(1)
    println("after delete: $queue")
}
