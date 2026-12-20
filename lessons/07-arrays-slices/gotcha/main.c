#include <stdio.h>

// The parameter looks like an array, but C passes a pointer to its first row.
static void mark_center(char board[3][3]) {
    board[1][1] = 'X';
}

int main(void) {
    char board[3][3];
    for (int r = 0; r < 3; r++)
        for (int c = 0; c < 3; c++)
            board[r][c] = '.';
    mark_center(board);
    for (int r = 0; r < 3; r++)
        printf("[%c %c %c]\n", board[r][0], board[r][1], board[r][2]);
    return 0;
}
