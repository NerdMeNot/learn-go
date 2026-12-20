#include <algorithm>
#include <iostream>
#include <map>
#include <string>
#include <vector>

struct Player { std::string name; int score; };

int main() {
    std::vector<Player> players{{"cy", 70}, {"ana", 90}, {"bo", 70}, {"di", 85}};
    // Highest score first; equal scores by name.
    std::ranges::sort(players, [](const Player &a, const Player &b) {
        return a.score != b.score ? a.score > b.score : a.name < b.name;
    });
    std::cout << "ranked:";
    for (const auto &p : players) std::cout << " " << p.name << ":" << p.score;
    std::cout << "\n";

    std::vector<int> scores{70, 90, 70, 85};
    std::ranges::sort(scores);
    std::cout << "sorted:";
    for (int s : scores) std::cout << " " << s;
    std::cout << "\n";
    auto it = std::ranges::lower_bound(scores, 85);
    std::cout << "85 at index " << (it - scores.begin()) << " " << std::boolalpha << (it != scores.end() && *it == 85) << "\n";
    std::cout << "has 100? " << (std::ranges::find(scores, 100) != scores.end()) << "\n";
    auto [lo, hi] = std::ranges::minmax(scores);
    std::cout << "min, max: " << lo << " " << hi << "\n";
    scores.erase(std::unique(scores.begin(), scores.end()), scores.end());
    std::cout << "unique:";
    for (int s : scores) std::cout << " " << s;
    std::cout << "\n";

    std::map<std::string, int> ages{{"cy", 41}, {"ana", 30}, {"bo", 25}}; // std::map keeps keys sorted
    std::cout << "keys:";
    for (const auto &[k, v] : ages) std::cout << " " << k;
    std::cout << "\n";
}
