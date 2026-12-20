<?php
function markCenter(array $board): void {
    $board[1][1] = "X";
}

$board = array_fill(0, 3, array_fill(0, 3, "."));
markCenter($board);
foreach ($board as $row) {
    echo "[" . implode(" ", $row) . "]\n";
}
