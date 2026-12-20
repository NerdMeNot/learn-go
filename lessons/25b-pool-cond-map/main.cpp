#include <condition_variable>
#include <deque>
#include <iostream>
#include <mutex>
#include <thread>
#include <vector>

// A bounded queue: put waits while it is full, get waits while it is empty.
class Queue {
    std::mutex mu;
    std::condition_variable not_full, not_empty;
    size_t limit;

public:
    std::deque<int> items;
    explicit Queue(size_t limit) : limit(limit) {}

    void put(int item) {
        std::unique_lock lock(mu);
        not_full.wait(lock, [&] { return items.size() < limit; }); // the predicate form loops for you
        items.push_back(item);
        not_empty.notify_one();
    }

    int get() {
        std::unique_lock lock(mu);
        not_empty.wait(lock, [&] { return !items.empty(); });
        int item = items.front();
        items.pop_front();
        not_full.notify_one();
        return item;
    }
};

int main() {
    Queue q(2);
    long sums[2] = {0, 0};
    {
        std::vector<std::jthread> threads;
        for (int p = 0; p < 2; p++)
            threads.emplace_back([&q, p] { for (int i = 0; i < 50; i++) q.put(p * 100 + i); });
        for (int c = 0; c < 2; c++)
            threads.emplace_back([&q, &sums, c] { for (int i = 0; i < 50; i++) sums[c] += q.get(); });
    }
    std::cout << "total of the 100 items: " << sums[0] + sums[1] << "\n";
    std::cout << "left in the queue: " << q.items.size() << "\n";
}
