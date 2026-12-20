function markCenter(board: string[][]): void {
  board[1][1] = "X";
}

const board: string[][] = [0, 1, 2].map(() => [".", ".", "."]);
markCenter(board);
for (const row of board) {
  console.log(`[${row.join(" ")}]`);
}
