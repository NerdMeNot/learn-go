import java.io.BufferedReader;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;

public class Main {
    public static void main(String[] args) throws IOException {
        Files.writeString(Path.of("app.log"), "start\n" + "x".repeat(100_000) + "\nend\n");

        int lines = 0;
        try (BufferedReader r = Files.newBufferedReader(Path.of("app.log"))) {
            while (r.readLine() != null) lines++;
        }
        System.out.println("lines: " + lines);
    }
}
