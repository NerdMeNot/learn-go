#include <functional>
#include <iostream>
#include <string>

struct Writer {
    virtual void write(const std::string& s) = 0;
    virtual ~Writer() = default;
};
struct Flusher {
    virtual void flush() = 0;
    virtual ~Flusher() = default;
};

struct Response : Writer, Flusher {
    std::string body;
    bool flushed = false;
    void write(const std::string& s) override { body += s; }
    void flush() override { flushed = true; }
};

// Wraps a Writer to remember the status code.
struct StatusRecorder : Writer {
    Writer& w;
    int status = 200;
    explicit StatusRecorder(Writer& inner) : w(inner) {}
    void write(const std::string& s) override { w.write(s); }
    void write_header(int code) { status = code; }
};

void events(Writer& w) {
    w.write("event: 1\n");
    if (auto f = dynamic_cast<Flusher*>(&w)) f->flush();
}

std::function<void(Writer&)> log_status(std::function<void(Writer&)> handler) {
    return [handler](Writer& w) {
        StatusRecorder rec(w);
        handler(rec);
        std::cout << "status: " << rec.status << "\n";
    };
}

int main() {
    Response w;
    log_status(events)(w);
    std::cout << "flushed: " << std::boolalpha << w.flushed << "\n";
}
