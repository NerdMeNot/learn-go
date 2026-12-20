import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.NoSuchFileException;
import java.nio.file.Path;
import java.util.Comparator;
import java.util.HashMap;
import java.util.Map;
import java.util.stream.Stream;

// Java has no test runner in the JDK (JUnit 5 is the usual one, with @TempDir); plain checks here.
public class Main {
    static Map<String, String> loadConfig(Path path) throws IOException {
        Map<String, String> cfg = new HashMap<>();
        for (String raw : Files.readAllLines(path)) {
            String line = raw.strip();
            if (line.isEmpty() || line.startsWith("#")) continue;
            int i = line.indexOf('=');
            if (i < 0) throw new IOException(path + ": no = in " + line);
            cfg.put(line.substring(0, i).strip(), line.substring(i + 1).strip());
        }
        return cfg;
    }

    public static void main(String[] args) throws IOException {
        Path dir = Files.createTempDirectory("app-");
        try {
            Path conf = dir.resolve("app.conf");
            Files.writeString(conf, "# shop settings\nport = 8080\nname = shop\n");
            if (!loadConfig(conf).equals(Map.of("port", "8080", "name", "shop"))) throw new AssertionError("wrong config");
            System.out.println("ok: loads a config");
            try { loadConfig(dir.resolve("missing.conf")); throw new AssertionError("no error"); }
            catch (NoSuchFileException e) { System.out.println("ok: missing file"); }
        } finally {
            try (Stream<Path> files = Files.walk(dir)) {
                files.sorted(Comparator.reverseOrder()).forEach(p -> p.toFile().delete());
            }
        }
    }
}
