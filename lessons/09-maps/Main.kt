fun main() {
    val ages = mutableMapOf("ana" to 30, "bo" to 25)
    ages["cy"] = 41

    println("ana: ${ages["ana"]}")
    println("zed: ${ages["zed"] ?: 0}") // ages["zed"] is an Int?, null when missing

    println("zed there? ${"zed" in ages} ${ages.getOrDefault("zed", 0)}")

    ages.remove("bo")
    println("len: ${ages.size}")

    for (name in ages.keys.sorted()) {
        println("$name ${ages[name]}")
    }
}
