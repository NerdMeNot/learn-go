#include <algorithm>
#include <cerrno>
#include <cstring>
#include <fstream>
#include <iostream>
#include <iterator>
#include <sstream>
#include <string>

int main() {
    std::ofstream("notes.txt") << "buy milk\ncall ana\n\nfix bike\n";

    std::ifstream whole("notes.txt", std::ios::binary); // the whole file at once
    std::string data((std::istreambuf_iterator<char>(whole)), std::istreambuf_iterator<char>());
    std::cout << data.size() << " bytes, " << std::count(data.begin(), data.end(), '\n') << " lines\n";

    std::ifstream f("notes.txt"); // or a line at a time
    std::string line;
    for (int n = 1; std::getline(f, line); n++) {
        if (!line.empty()) std::cout << n << ": " << line << "\n";
    }

    std::ifstream missing("missing.txt");
    if (!missing) {
        std::cout << "missing.txt: " << std::strerror(errno) << "\n";
        std::cout << "does not exist? " << (errno == ENOENT ? "true" : "false") << "\n";
    }
}
