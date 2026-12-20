class Sharder(private val n: Int) {
    init {
        require(n >= 1) { "sharder: need at least one shard" }
    }

    fun shard(key: Int) = key % n
}

class Cache {
    val sharder: Sharder // a property with no value
}

fun main() {
    val s = Sharder(4)
    println("shard: ${s.shard(10)}")
    val c = Cache()
    println("shard: ${c.sharder.shard(10)}")
}
