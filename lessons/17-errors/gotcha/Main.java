import java.io.IOException;
import java.io.UncheckedIOException;
import java.nio.file.Files;
import java.nio.file.NoSuchFileException;
import java.nio.file.Path;

public class Main {
    static byte[] loadConfig(String path) {
        try {
            return Files.readAllBytes(Path.of(path));
        } catch (IOException e) {
            throw new UncheckedIOException("load config", e); // keeps e as the cause
        }
    }

    public static void main(String[] args) {
        try {
            byte[] data = loadConfig("app.json");
            System.out.println("config: " + data.length + " bytes");
        } catch (UncheckedIOException e) {
            if (e.getCause() instanceof NoSuchFileException) {
                System.out.println("no config file, using defaults");
            } else {
                System.out.println("giving up: " + e);
            }
        }
    }
}
