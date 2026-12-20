// Doesn't compile: readString throws a checked IOException, and nobody handles it.
import java.nio.file.Files;
import java.nio.file.Path;

public class Checked {
    static String readConfig() {
        return Files.readString(Path.of("config.toml"));
    }

    public static void main(String[] args) {
        System.out.println(readConfig());
    }
}
