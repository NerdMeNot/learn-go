import java.io.IOException;
import java.io.UncheckedIOException;
import java.nio.file.Files;
import java.nio.file.NoSuchFileException;
import java.nio.file.Path;
import java.util.logging.Logger;

public class Main {
    static {
        // java.util.logging prints a date line by default; this keeps one plain line.
        System.setProperty("java.util.logging.SimpleFormatter.format", "level=%4$s msg=%5$s%n");
    }

    static final Logger log = Logger.getLogger("main");

    static byte[] loadConfig(String path) {
        try {
            return Files.readAllBytes(Path.of(path));
        } catch (IOException e) {
            throw new UncheckedIOException("load config", e);
        }
    }

    public static void main(String[] args) {
        byte[] data;
        try {
            data = loadConfig("app.json");
        } catch (UncheckedIOException e) {
            if (!(e.getCause() instanceof NoSuchFileException)) throw e;
            log.warning("using default config err=\"load config: " + e.getCause().getMessage() + "\"");
            data = "{}".getBytes();
        }
        log.info("started config_bytes=" + data.length + " port=8080");
    }
}
