#include <iostream>
#include <string>
#include <vector>

static void print(const char *label, const std::vector<std::string> &v) {
    std::cout << label << "[";
    for (size_t i = 0; i < v.size(); i++) std::cout << (i ? " " : "") << v[i];
    std::cout << "]";
}

int main() {
    std::vector<std::string> queue;
    queue.insert(queue.end(), {"a", "b", "c"});
    print("queue: ", queue);
    std::cout << " len: " << queue.size() << "\n";

    std::string next = queue.front();
    queue.erase(queue.begin()); // drop the first element
    std::cout << "next: " << next << " ";
    print("rest: ", queue);
    std::cout << "\n";

    std::vector<std::string> more{"d", "e"};
    queue.insert(queue.end(), more.begin(), more.end());
    print("queue: ", queue);
    std::cout << "\n";

    auto backup = queue; // copying a vector copies its elements
    queue[0] = "B";
    print("queue: ", queue);
    print(" backup: ", backup);
    std::cout << "\n";

    queue.erase(queue.begin() + 1);
    print("after delete: ", queue);
    std::cout << "\n";
}
