<?php
// PHPUnit's createMock() is the usual tool; it is not installed here, so the spy is written by hand.
interface Mailer {
    public function send(string $to, string $subject): void;
}

function welcome(Mailer $mailer, array $users): void {
    foreach ($users as $u) $mailer->send($u, 'Welcome!');
}

$spy = new class implements Mailer {
    public array $sent = [];
    public function send(string $to, string $subject): void { $this->sent[] = $to; }
};
welcome($spy, ['ana@example.com', 'bo@example.com']);
assert($spy->sent === ['ana@example.com', 'bo@example.com']);
echo 'ok: sent to ', implode(', ', $spy->sent), PHP_EOL;
