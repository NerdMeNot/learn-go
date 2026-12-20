import java.util.ArrayList;
import java.util.List;

public class Main {
    public static void main(String[] args) {
        List<String> path = new ArrayList<>(List.of("home", "ana"));
        path.add("docs");

        List<String> photos = new ArrayList<>(path);
        photos.add("photos");
        List<String> music = new ArrayList<>(path);
        music.add("music");

        System.out.println("photos: [" + String.join(" ", photos) + "]");
        System.out.println("music: [" + String.join(" ", music) + "]");
    }
}
