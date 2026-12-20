var board = new string[3, 3];
for (int r = 0; r < 3; r++)
    for (int c = 0; c < 3; c++)
        board[r, c] = ".";

MarkCenter(board);
for (int r = 0; r < 3; r++)
{
    Console.WriteLine($"[{board[r, 0]} {board[r, 1]} {board[r, 2]}]");
}

static void MarkCenter(string[,] board)
{
    board[1, 1] = "X";
}
