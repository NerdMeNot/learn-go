<?php
interface Mailer {
    public function send(string $to, string $subject): void;
}

class SpyMailer implements Mailer {
    public array $sent = [];
    public function send(string $to, string $subject): void { $this->sent[] = $to; }
}

function welcome(Mailer $m, array $users): void {
    foreach ($users as $u) $m->send($u, 'Welcome!');
}

$spy = new SpyMailer();
welcome($spy, ['ana@example.com', 'bo@example.com']);
echo 'mails sent: ', count($spy->sent), PHP_EOL;
