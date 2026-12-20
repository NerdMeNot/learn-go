import java.util.Collections;
import java.util.IdentityHashMap;
import java.util.Set;

public class Main {
    static int distinctObjects(String[] xs) {
        Set<String> seen = Collections.newSetFromMap(new IdentityHashMap<>());
        Collections.addAll(seen, xs);
        return seen.size();
    }

    public static void main(String[] args) {
        String[] countries = {"Germany", "Netherlands", "United Kingdom"};
        int n = 1_000_000;
        String[] plain = new String[n];
        for (int i = 0; i < n; i++) plain[i] = new String(countries[i % 3]); // a fresh copy each
        System.out.println("string objects, plain:    " + distinctObjects(plain));
        String[] interned = new String[n];
        for (int i = 0; i < n; i++) interned[i] = plain[i].intern(); // one canonical copy
        System.out.println("string objects, interned: " + distinctObjects(interned));
        System.out.println("same country, same object: " + (interned[0] == interned[3]));
    }
}
