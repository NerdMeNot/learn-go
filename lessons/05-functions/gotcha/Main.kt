fun scale(vararg scores: Int): IntArray {
    val top = scores.max()
    for (i in scores.indices) scores[i] = scores[i] * 100 / top
    return scores
}

fun main() {
    val raw = intArrayOf(30, 45, 60)
    val pct = scale(*raw)
    println("pct: ${pct.contentToString()}")
    println("raw: ${raw.contentToString()}")
}
