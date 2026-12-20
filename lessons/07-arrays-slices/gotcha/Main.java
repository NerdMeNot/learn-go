public class Main {
    static void markCenter(String[][] board) {
        board[1][1] = "X";
    }

    public static void main(String[] args) {
        String[][] board = new String[3][3];
        for (String[] row : board) java.util.Arrays.fill(row, ".");
        markCenter(board);
        for (String[] row : board) {
            System.out.println("[" + String.join(" ", row) + "]");
        }
    }
}
