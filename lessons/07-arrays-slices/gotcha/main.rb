def mark_center(board)
  board[1][1] = "X"
end

board = Array.new(3) { Array.new(3, ".") }
mark_center(board)
board.each { |row| puts "[#{row.join(" ")}]" }
