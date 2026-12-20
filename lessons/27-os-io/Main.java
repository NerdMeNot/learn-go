import java.io.BufferedReader;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.NoSuchFileException;
import java.nio.file.Path;

public class Main {
    public static void main(String[] args) throws IOException {
        Files.writeString(Path.of("notes.txt"), "buy milk\ncall ana\n\nfix bike\n");

        byte[] data = Files.readAllBytes(Path.of("notes.txt")); // the whole file at once
        long lines = new String(data).chars().filter(c -> c == '\n').count();
        System.out.println(data.length + " bytes, " + lines + " lines");

        try (BufferedReader r = Files.newBufferedReader(Path.of("notes.txt"))) { // or a line at a time
            String line;
            for (int n = 1; (line = r.readLine()) != null; n++) {
                if (!line.isEmpty()) System.out.println(n + ": " + line);
            }
        }

        try {
            Files.readString(Path.of("missing.txt"));
        } catch (NoSuchFileException e) {
            System.out.println(e);
            System.out.println("does not exist? true");
        }
    }
}
