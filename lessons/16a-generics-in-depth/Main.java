import java.util.List;
import java.util.stream.Collectors;

public class Main {
    record Invoice(String id, int amount, boolean paid) {
        boolean isPaid() {
            return paid;
        }
    }

    public static void main(String[] args) {
        List<Invoice> invoices = List.of(
                new Invoice("INV-1", 120, true),
                new Invoice("INV-2", 80, false),
                new Invoice("INV-3", 230, true));

        // Invoice::isPaid is a method reference; Stream.map is a generic method <R>.
        int paid = invoices.stream()
                .filter(Invoice::isPaid)
                .map(Invoice::amount)
                .reduce(0, Integer::sum);
        System.out.println("paid total: " + paid);

        List<String> ids = invoices.stream().map(Invoice::id).collect(Collectors.toList());
        System.out.println("ids: " + ids + " (" + ids.getClass().getSimpleName() + ")");
    }
}
