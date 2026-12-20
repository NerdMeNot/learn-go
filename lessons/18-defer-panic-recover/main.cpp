#include <iostream>
#include <optional>
#include <stdexcept>
#include <string>
#include <vector>

// RAII: a destructor runs when the object goes out of scope, last constructed first.
struct Say {
    std::string msg;
    ~Say() { std::cout << msg << "\n"; }
};

std::optional<std::string> process(const std::string& name, const std::vector<unsigned char>& data) {
    std::cout << "open " << name << "\n";
    Say close{"close " + name};
    std::cout << "lock\n";
    try {
        Say unlock{"unlock"};
        int b = data.at(3);  // .at checks the index, and throws
        std::cout << "fourth byte: " << b << "\n";
    } catch (const std::out_of_range& e) {
        return "process " + name + ": caught: " + e.what();
    }
    return std::nullopt;
}

int main() {
    auto r = process("good.gif", {'G', 'I', 'F', '8', '9', 'a'});
    std::cout << "result: " << r.value_or("(none)") << "\n";
    r = process("bad.gif", {'G', 'I'});
    std::cout << "result: " << r.value_or("(none)") << "\n";
}
