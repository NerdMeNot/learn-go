import java.nio.file.Files;
import java.nio.file.Path;

public class Main {
    public static void main(String[] args) throws Exception {
        String text = Files.readString(Path.of("config.txt")).strip();
        int port = Integer.parseInt(text.replaceFirst("^port=", ""));
        System.out.println("starting server on port " + port);
    }
}
