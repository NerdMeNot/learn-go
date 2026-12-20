#include <iostream>
#include <map>
#include <string>

int main() {
    // std::map keeps its keys sorted; std::unordered_map is the hash table.
    std::map<std::string, int> ages = {{"ana", 30}, {"bo", 25}};
    ages["cy"] = 41;

    std::cout << "ana: " << ages.at("ana") << "\n";
    auto it = ages.find("zed"); // ages["zed"] would insert a 0
    std::cout << "zed: " << (it == ages.end() ? 0 : it->second) << "\n";

    bool ok = ages.contains("zed");
    std::cout << "zed there? " << std::boolalpha << ok << " " << (ok ? ages.at("zed") : 0) << "\n";

    ages.erase("bo");
    std::cout << "len: " << ages.size() << "\n";

    for (const auto &[name, age] : ages) {
        std::cout << name << " " << age << "\n";
    }
}
