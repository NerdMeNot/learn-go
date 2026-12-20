public class Main {
    static String process(String name, byte[] data) {
        System.out.println("open " + name);
        try {
            System.out.println("lock");
            try {
                System.out.println("fourth byte: " + data[3]);
            } finally {
                System.out.println("unlock");
            }
        } catch (ArrayIndexOutOfBoundsException e) {
            return "process " + name + ": caught: " + e.getMessage();
        } finally {
            System.out.println("close " + name);
        }
        return null;
    }

    public static void main(String[] args) {
        System.out.println("result: " + process("good.gif", "GIF89a".getBytes()));
        System.out.println("result: " + process("bad.gif", "GI".getBytes()));
    }
}
