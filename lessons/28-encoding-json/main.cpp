#include <iostream>
#include <string>
#include <vector>

// The C++ standard library has no JSON; projects add a library such as
// nlohmann/json. This program fills the struct itself and writes the JSON by hand.
struct User {
    std::string name;
    int age;
    std::vector<std::string> tags;
};

std::string to_json(const User &u) {
    std::string tags;
    for (const auto &t : u.tags) tags += (tags.empty() ? "\"" : ",\"") + t + "\"";
    return "{\"name\":\"" + u.name + "\",\"age\":" + std::to_string(u.age) + ",\"tags\":[" + tags + "]}";
}

int main() {
    User u{"Ana", 30, {"admin", "dev"}};
    std::cout << "decoded: {" << u.name << " " << u.age << "} (built by hand: no parser in the standard library)\n";
    std::cout << "next year: " << u.age + 1 << "\n";

    u.age++;
    std::cout << "encoded: " << to_json(u) << "\n";
}
