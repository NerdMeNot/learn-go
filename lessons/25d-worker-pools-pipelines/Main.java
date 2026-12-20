import java.util.*;
import java.util.concurrent.*;

public class Main {
    static int running = 0, most = 0;

    static synchronized void enter() { running++; most = Math.max(most, running); }
    static synchronized void leave() { running--; }

    static String shout(String word) throws InterruptedException {
        enter();
        Thread.sleep(word.length() * 10L); // the slow part
        leave();
        return word.toUpperCase();
    }

    public static void main(String[] args) throws Exception {
        List<String> words = List.of("pipelines", "go", "worker", "fan", "out", "in");
        ExecutorService pool = Executors.newFixedThreadPool(3); // the limit
        List<Callable<String>> calls = new ArrayList<>();
        for (String w : words) calls.add(() -> shout(w));
        List<String> out = new ArrayList<>();
        for (Future<String> f : pool.invokeAll(calls)) out.add(f.get()); // futures keep the order
        pool.shutdown();
        System.out.println(out);
        System.out.println("calls at once, at most: " + most);
    }
}
