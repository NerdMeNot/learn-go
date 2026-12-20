def mark_center(board):
    board[1][1] = "X"


board = [["." for _ in range(3)] for _ in range(3)]
mark_center(board)
for row in board:
    print("[" + " ".join(row) + "]")
