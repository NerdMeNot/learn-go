#include <any>
#include <iostream>
#include <map>
#include <string>

int main() {
    // The C++ standard library has no JSON parser. This map holds what a
    // decoder that reads every number as a double, as Go's does, would give.
    std::map<std::string, std::any> data{{"name", std::string("Ana")}, {"age", 30.0}};

    auto name = std::any_cast<std::string>(data["name"]);
    auto age = std::any_cast<int>(data["age"]);
    std::cout << name << " next year: " << age + 1 << "\n";
}
