#include <iostream>
#include <stdexcept>

class Sharder {
public:
    explicit Sharder(int n) : n_(n) {
        if (n < 1) throw std::invalid_argument("sharder: need at least one shard");
    }
    int shard(int key) const { return key % n_; }

private:
    int n_;
};

struct Cache {
    Sharder sharder; // no default constructor to call
};

int main() {
    Sharder s(4);
    std::cout << "shard: " << s.shard(10) << "\n";
    Cache c;
    std::cout << "shard: " << c.sharder.shard(10) << "\n";
}
