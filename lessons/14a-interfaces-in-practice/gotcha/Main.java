import java.util.function.Consumer;

public class Main {
    interface Writer { void write(String s); }
    interface Flusher { void flush(); }

    static class Response implements Writer, Flusher {
        StringBuilder body = new StringBuilder();
        boolean flushed;
        public void write(String s) { body.append(s); }
        public void flush() { flushed = true; }
    }

    // Wraps a Writer to remember the status code.
    static class StatusRecorder implements Writer {
        final Writer w;
        int status = 200;
        StatusRecorder(Writer w) { this.w = w; }
        public void write(String s) { w.write(s); }
        void writeHeader(int code) { status = code; }
    }

    static void events(Writer w) {
        w.write("event: 1\n");
        if (w instanceof Flusher f) f.flush();
    }

    static Consumer<Writer> logStatus(Consumer<Writer> handler) {
        return w -> {
            StatusRecorder rec = new StatusRecorder(w);
            handler.accept(rec);
            System.out.println("status: " + rec.status);
        };
    }

    public static void main(String[] args) {
        Response w = new Response();
        logStatus(Main::events).accept(w);
        System.out.println("flushed: " + w.flushed);
    }
}
