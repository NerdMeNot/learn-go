<?php
interface Writer { public function write(string $s): void; }
interface Flusher { public function flush(): void; }

class Response implements Writer, Flusher
{
    public string $body = "";
    public bool $flushed = false;
    public function write(string $s): void { $this->body .= $s; }
    public function flush(): void { $this->flushed = true; }
}

// Wraps a Writer to remember the status code.
class StatusRecorder implements Writer
{
    public int $status = 200;
    public function __construct(private Writer $w) {}
    public function write(string $s): void { $this->w->write($s); }
    public function writeHeader(int $code): void { $this->status = $code; }
}

function events(Writer $w): void
{
    $w->write("event: 1\n");
    if ($w instanceof Flusher) {
        $w->flush();
    }
}

function logStatus(callable $handler): callable
{
    return function (Writer $w) use ($handler): void {
        $rec = new StatusRecorder($w);
        $handler($rec);
        echo "status: {$rec->status}\n";
    };
}

$w = new Response();
logStatus('events')($w);
echo "flushed: ", $w->flushed ? "true" : "false", "\n";
