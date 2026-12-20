#include <iostream>
#include <thread>
#include <vector>

int main() {
    std::vector<int> squares(5);
    {
        std::vector<std::jthread> workers;
        for (int id = 0; id < 3; id++) {
            workers.emplace_back([&squares, id] {
                for (int i = id; i < 5; i += 3) squares[i] = (i + 1) * (i + 1);
            });
        }
    } // a jthread joins when it goes out of scope: none can be left behind
    std::cout << "squares: [";
    for (size_t i = 0; i < squares.size(); i++) std::cout << (i ? " " : "") << squares[i];
    std::cout << "]\n";
}
