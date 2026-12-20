fun main() {
    val team = listOf("ana", "bo", "cy", "di")
    val rota = team.filterIndexed { i, _ -> i != 1 } // read-only lists: operations return new lists
    println("rota: $rota")
    println("team: $team")
}
