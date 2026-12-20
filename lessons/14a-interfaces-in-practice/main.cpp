#include <iostream>
#include <sstream>
#include <string>
#include <vector>

// Nominal: an abstract base class, and a class fits only by deriving from it.
struct LineWriter {
    virtual void write_string(const std::string& s) = 0;
    virtual ~LineWriter() = default;
};

void report(LineWriter& w, const std::vector<std::string>& items) {
    for (size_t i = 0; i < items.size(); i++)
        w.write_string(std::to_string(i + 1) + ". " + items[i] + "\n");
}

// std::ostream cannot derive from LineWriter, so an adapter does.
struct OstreamWriter : LineWriter {
    std::ostream& out;
    explicit OstreamWriter(std::ostream& o) : out(o) {}
    void write_string(const std::string& s) override { out << s; }
};

int main() {
    std::vector<std::string> items{"plug", "socket"};

    OstreamWriter to_stdout(std::cout);
    report(to_stdout, items);

    std::ostringstream ss;
    OstreamWriter to_string(ss);
    report(to_string, items);
    std::cout << "the ostringstream holds " << ss.str().size() << " bytes\n";
}
