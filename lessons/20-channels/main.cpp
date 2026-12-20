#include <condition_variable>
#include <iostream>
#include <mutex>
#include <optional>
#include <queue>
#include <sstream>
#include <string>
#include <thread>

// The standard library has no channel; this is the usual hand-written one.
template <typename T>
class Channel {
    std::queue<T> items;
    bool closed = false;
    std::mutex m;
    std::condition_variable cv;

public:
    void send(T v) {
        { std::lock_guard lock(m); items.push(std::move(v)); }
        cv.notify_one();
    }
    void close() {
        { std::lock_guard lock(m); closed = true; }
        cv.notify_all();
    }
    std::optional<T> receive() {  // empty optional: closed and drained
        std::unique_lock lock(m);
        cv.wait(lock, [&] { return !items.empty() || closed; });
        if (items.empty()) return std::nullopt;
        T v = std::move(items.front());
        items.pop();
        return v;
    }
};

int main() {
    Channel<std::string> words;
    std::jthread producer([&] {
        std::istringstream in("share memory by communicating");
        for (std::string w; in >> w;) words.send(w);
        words.close();
    });
    while (auto w = words.receive()) {
        std::cout << "got: " << *w << "\n";
    }
    std::cout << "after close: has_value=" << std::boolalpha << words.receive().has_value() << "\n";
}
