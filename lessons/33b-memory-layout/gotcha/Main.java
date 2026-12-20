import java.util.ArrayList;
import java.util.Arrays;

public class Main {
    static byte[] load(int i) {
        byte[] data = new byte[1 << 20]; // a 1 MiB file, read whole
        Arrays.fill(data, (byte) i);
        return data;
    }

    static byte[] header(int i) {
        return Arrays.copyOfRange(load(i), 0, 64); // Java's way to take part of an array: a copy
    }

    public static void main(String[] args) {
        var headers = new ArrayList<byte[]>();
        for (int i = 0; i < 100; i++) headers.add(header(i));
        System.gc();
        var rt = Runtime.getRuntime();
        long mb = (rt.totalMemory() - rt.freeMemory()) >> 20;
        System.out.println("headers kept: " + headers.size() + " x " + headers.get(0).length + " bytes");
        System.out.println("heap in use after System.gc(), under 10 MB: " + (mb < 10));
    }
}
