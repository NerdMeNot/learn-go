#include <iostream>
#include <string>
#include <unordered_map>

struct Inventory {
    std::unordered_map<std::string, int> counts; // declared: constructed empty
};

int main() {
    Inventory inv;
    std::cout << "apples: " << inv.counts["apple"] << "\n";
    inv.counts["apple"] = 3;
    std::cout << "apples: " << inv.counts["apple"] << "\n";
}
