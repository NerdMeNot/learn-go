#include <fstream>
#include <iostream>
#include <string>

int main() {
    std::ofstream("app.log") << "start\n" << std::string(100000, 'x') << "\nend\n";

    int lines = 0;
    std::ifstream f("app.log");
    for (std::string line; std::getline(f, line);) lines++;
    std::cout << "lines: " << lines << "\n";
}
