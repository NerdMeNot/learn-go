import java.util.stream.Stream;

public class Main {
    public static void main(String[] args) {
        Stream<Integer> s = Stream.iterate(1, n -> n + 1)
                .peek(n -> System.out.println("stream: producing " + n))
                .limit(2);
        s.forEach(n -> System.out.println("got " + n));
        System.out.println("second use of the same stream:");
        s.forEach(n -> System.out.println("got " + n));
    }
}
