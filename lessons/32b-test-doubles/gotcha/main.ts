interface Mailer {
  send(to: string, subject: string): void;
}

class SpyMailer implements Mailer {
  sent: string[] = [];
  send(to: string, _subject: string): void {
    this.sent.push(to);
  }
}

function welcome(m: Mailer, users: string[]): void {
  for (const u of users) m.send(u, "Welcome!");
}

const spy = new SpyMailer();
welcome(spy, ["ana@example.com", "bo@example.com"]);
console.log("mails sent:", spy.sent.length);
