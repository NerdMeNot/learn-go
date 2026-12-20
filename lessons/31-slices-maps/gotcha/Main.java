import java.util.ArrayList;
import java.util.List;

public class Main {
    public static void main(String[] args) {
        List<String> team = new ArrayList<>(List.of("ana", "bo", "cy", "di"));
        List<String> rota = new ArrayList<>(team); // a copy; team.remove(1) would change team
        rota.remove(1);
        System.out.println("rota: " + rota);
        System.out.println("team: " + team);
    }
}
