#include <iostream>
#include <ranges>
#include <string>
#include <vector>

struct Invoice {
    std::string id;
    int amount;
    bool paid;
    bool is_paid() const { return paid; }
};

int main() {
    std::vector<Invoice> invoices{
        {"INV-1", 120, true},
        {"INV-2", 80, false},
        {"INV-3", 230, true},
    };

    // Range adaptors are templates; &Invoice::is_paid is a member-function pointer
    // that views::filter calls through std::invoke.
    auto amounts = invoices | std::views::filter(&Invoice::is_paid) |
                   std::views::transform(&Invoice::amount);
    int paid = 0;
    for (int n : amounts) {
        paid += n;
    }
    std::cout << "paid total: " << paid << "\n";

    std::cout << "ids: [";
    const char *sep = "";
    for (const auto &id : invoices | std::views::transform(&Invoice::id)) {
        std::cout << sep << id;
        sep = " ";
    }
    std::cout << "]\n";
}
