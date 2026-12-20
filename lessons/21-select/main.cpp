#include <chrono>
#include <condition_variable>
#include <iostream>
#include <mutex>
#include <optional>
#include <string>
#include <thread>

using namespace std::chrono_literals;

// A one-slot box: the first thread to put an answer in wins, and a waiter can
// give up after a timeout. C++ has no select, so it is built from a mutex and a
// condition variable.
struct FirstAnswer {
    std::mutex m;
    std::condition_variable cv;
    std::optional<std::string> answer;

    void put(std::string s) {
        std::lock_guard lock(m);
        if (!answer) answer = s;
        cv.notify_all();
    }
    std::optional<std::string> wait(std::chrono::milliseconds limit) {
        std::unique_lock lock(m);
        cv.wait_for(lock, limit, [&] { return answer.has_value(); });
        return answer;
    }
};

std::thread fetch(FirstAnswer &box, std::string mirror, std::chrono::milliseconds delay) {
    return std::thread([&box, mirror, delay] {
        std::this_thread::sleep_for(delay);
        box.put(mirror);
    });
}

int main() {
    FirstAnswer ab, c;
    std::thread ta = fetch(ab, "mirror-a", 300ms);
    std::thread tb = fetch(ab, "mirror-b", 30ms);
    if (auto m = ab.wait(150ms)) std::cout << "first answer: " << *m << "\n";
    else std::cout << "no answer in 150ms\n";

    std::thread tc = fetch(c, "mirror-c", 500ms);
    if (auto m = c.wait(150ms)) std::cout << "answer: " << *m << "\n";
    else std::cout << "mirror-c: no answer in 150ms\n";

    ta.join(); // a std::thread must be joined (or detached) before it is destroyed
    tb.join();
    tc.join();
}
