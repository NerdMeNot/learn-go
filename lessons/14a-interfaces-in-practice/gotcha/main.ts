interface Writer {
  write(s: string): void;
}
interface Flusher {
  flush(): void;
}

class Response implements Writer, Flusher {
  body = "";
  flushed = false;
  write(s: string) { this.body += s; }
  flush() { this.flushed = true; }
}

// Wraps a Writer to remember the status code.
class StatusRecorder implements Writer {
  status = 200;
  constructor(private w: Writer) {}
  write(s: string) { this.w.write(s); }
  writeHeader(code: number) { this.status = code; }
}

function events(w: Writer): void {
  w.write("event: 1\n");
  if ("flush" in w) (w as Flusher).flush();
}

function logStatus(handler: (w: Writer) => void) {
  return (w: Writer) => {
    const rec = new StatusRecorder(w);
    handler(rec);
    console.log("status:", rec.status);
  };
}

const w = new Response();
logStatus(events)(w);
console.log("flushed:", w.flushed);
