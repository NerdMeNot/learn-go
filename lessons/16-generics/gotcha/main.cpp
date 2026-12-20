#include <iostream>
#include <string>
#include <unordered_set>
#include <variant>
#include <vector>

// A value from the JSON: a string or a list of strings.
using Tag = std::variant<std::string, std::vector<std::string>>;

int main() {
    std::vector<Tag> tags = {"go", "web", "go", std::vector<std::string>{"a", "b"}};
    std::unordered_set<Tag> seen;  // needs std::hash<Tag>
    int unique = 0;
    for (const auto& t : tags)
        if (seen.insert(t).second) unique++;
    std::cout << "tags: " << tags.size() << "\nunique: " << unique << "\n";
}
