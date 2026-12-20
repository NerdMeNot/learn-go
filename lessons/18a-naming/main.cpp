#include <iostream>
#include <map>
#include <stdexcept>
#include <string>

constexpr std::size_t kMaxOwnerLen = 20; // one common style; the standard library has none for constants

class AccountNotFound : public std::runtime_error {
    using std::runtime_error::runtime_error;
};

class Account {
public:
    explicit Account(int id) : id_(id) {}
    int id() const { return id_; }
    const std::string& owner() const { return owner_; } // getter without get, as in Go
    void set_owner(const std::string& name) {
        if (name.size() > kMaxOwnerLen)
            throw std::length_error("owner \"" + name + "\": longer than " + std::to_string(kMaxOwnerLen) + " bytes");
        owner_ = name;
    }

private:
    int id_;
    std::string owner_;
};

class Store {
public:
    Account& find(int id) {
        auto it = by_id_.find(id);
        if (it == by_id_.end()) throw AccountNotFound("find " + std::to_string(id) + ": account not found");
        return it->second;
    }

private:
    std::map<int, Account> by_id_{{7, Account(7)}};
};

int main() {
    Store s;
    Account& a = s.find(7);
    a.set_owner("Ana");
    std::cout << "owner: " << a.owner() << "\n";
    try {
        a.set_owner("Anastasia Konstantinova");
    } catch (const std::length_error& e) {
        std::cout << "too long: " << e.what() << "\n";
    }
    try {
        s.find(8);
    } catch (const AccountNotFound& e) {
        std::cout << "error: " << e.what() << "\n";
        std::cout << "not found? true\n";
    }
}
