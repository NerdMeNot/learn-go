fun markCenter(board: Array<Array<String>>) {
    board[1][1] = "X"
}

fun main() {
    val board = Array(3) { Array(3) { "." } }
    markCenter(board)
    for (row in board) {
        println("[${row.joinToString(" ")}]")
    }
}
