#include <iostream>
#include <string>
#include <vector>

static void print(const char *label, const std::vector<std::string> &v) {
    std::cout << label << " [";
    for (size_t i = 0; i < v.size(); i++) std::cout << (i ? " " : "") << v[i];
    std::cout << "]\n";
}

int main() {
    std::vector<std::string> path{"home", "ana"};
    path.push_back("docs");

    auto photos = path; // copying a vector copies its elements
    photos.push_back("photos");
    auto music = path;
    music.push_back("music");

    print("photos:", photos);
    print("music:", music);
}
