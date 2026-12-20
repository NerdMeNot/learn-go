#include <cassert>
#include <iostream>
#include <string>
#include <vector>

// GoogleTest's gMock is the usual tool (MOCK_METHOD, EXPECT_CALL); here the spy is hand-written.
struct Mailer {
    virtual ~Mailer() = default;
    virtual void send(const std::string &to, const std::string &subject) = 0;
};

void welcome(Mailer &mailer, const std::vector<std::string> &users) {
    for (const auto &u : users) mailer.send(u, "Welcome!");
}

struct SpyMailer : Mailer {
    std::vector<std::string> sent;
    void send(const std::string &to, const std::string &) override { sent.push_back(to); }
};

int main() {
    SpyMailer spy;
    welcome(spy, {"ana@example.com", "bo@example.com"});
    assert((spy.sent == std::vector<std::string>{"ana@example.com", "bo@example.com"}));
    std::cout << "ok: sent to " << spy.sent[0] << ", " << spy.sent[1] << "\n";
}
