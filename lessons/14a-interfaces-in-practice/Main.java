public class Main {
    // Nominal: a class fits only if it says `implements LineWriter`.
    interface LineWriter {
        void writeString(String s);
    }

    static void report(LineWriter w, String[] items) {
        for (int i = 0; i < items.length; i++) {
            w.writeString((i + 1) + ". " + items[i] + "\n");
        }
    }

    static class StdoutWriter implements LineWriter {
        public void writeString(String s) { System.out.print(s); }
    }

    public static void main(String[] args) {
        String[] items = {"plug", "socket"};

        report(new StdoutWriter(), items);

        // StringBuilder cannot be made a LineWriter. A method reference
        // builds an adapter object that is one (LineWriter has one method).
        StringBuilder sb = new StringBuilder();
        report(sb::append, items);
        System.out.println("StringBuilder holds \"" + sb.toString().replace("\n", "\\n") + "\"");
    }
}
