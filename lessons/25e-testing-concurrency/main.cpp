#include <cassert>
#include <chrono>
#include <iostream>
#include <map>
#include <optional>
#include <string>

// The cache is a template on its clock, the way <chrono> code usually allows a test
// clock; the test's clock is moved by hand.
template <class Clock>
class Cache {
    typename Clock::duration ttl;
    std::map<std::string, std::pair<std::string, typename Clock::time_point>> data;

public:
    explicit Cache(typename Clock::duration ttl) : ttl(ttl) {}
    void set(const std::string& k, const std::string& v) { data[k] = {v, Clock::now() + ttl}; }
    std::optional<std::string> get(const std::string& k) {
        auto it = data.find(k);
        if (it == data.end() || Clock::now() > it->second.second) return std::nullopt;
        return it->second.first;
    }
};

struct FakeClock {
    using duration = std::chrono::nanoseconds;
    using time_point = std::chrono::time_point<FakeClock>;
    static inline time_point current{};
    static time_point now() { return current; }
};

int main() {
    using namespace std::chrono_literals;
    Cache<FakeClock> c(10min);
    c.set("session", "ana");
    FakeClock::current += 10min;
    assert(c.get("session") == "ana");
    FakeClock::current += 1ns;
    assert(!c.get("session"));
    std::cout << "ok: cache expiry\n";
}
