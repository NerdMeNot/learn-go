class SpyMailer:
    def __init__(self):
        self.sent = []

    def send(self, to, subject):
        self.sent.append(to)


def welcome(mailer, users):
    for u in users:
        mailer.send(u, "Welcome!")


spy = SpyMailer()
welcome(spy, ["ana@example.com", "bo@example.com"])
print("mails sent:", len(spy.sent))
