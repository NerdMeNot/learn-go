#include <array>
#include <iostream>

using Board = std::array<std::array<char, 3>, 3>;

void mark_center(Board board) {
    board[1][1] = 'X';
}

int main() {
    Board board;
    for (auto &row : board) row.fill('.');
    mark_center(board);
    for (const auto &row : board)
        std::cout << "[" << row[0] << " " << row[1] << " " << row[2] << "]\n";
}
