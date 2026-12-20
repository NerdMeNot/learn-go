import java.util.Arrays;

public class Main {
    static int[] scale(int... scores) {
        int top = Arrays.stream(scores).max().orElse(1);
        for (int i = 0; i < scores.length; i++) scores[i] = scores[i] * 100 / top;
        return scores;
    }

    public static void main(String[] args) {
        int[] raw = {30, 45, 60};
        int[] pct = scale(raw);
        System.out.println("pct: " + Arrays.toString(pct));
        System.out.println("raw: " + Arrays.toString(raw));
    }
}
