#include <iostream>
#include <string>
#include <vector>

struct Mailer {
    virtual ~Mailer() = default;
    virtual void send(const std::string &to, const std::string &subject) = 0;
};

struct SpyMailer : Mailer {
    std::vector<std::string> sent;
    void send(const std::string &to, const std::string &) override { sent.push_back(to); }
};

// An abstract class can only be taken by reference or pointer, so there is no copy here.
void welcome(Mailer &m, const std::vector<std::string> &users) {
    for (const auto &u : users) m.send(u, "Welcome!");
}

int main() {
    SpyMailer spy;
    welcome(spy, {"ana@example.com", "bo@example.com"});
    std::cout << "mails sent: " << spy.sent.size() << "\n";
}
