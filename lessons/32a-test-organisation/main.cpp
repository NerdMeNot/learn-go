#include <cassert>
#include <filesystem>
#include <fstream>
#include <map>
#include <random>
#include <stdexcept>
#include <string>
#include <iostream>

namespace fs = std::filesystem;

// C++ has no test framework in its standard library (GoogleTest and Catch2 are the usual
// ones); assert() stands in. A destructor plays the part of t.Cleanup.
struct TempDir {
    fs::path path = fs::temp_directory_path() / ("app-" + std::to_string(std::random_device{}()));
    TempDir() { fs::create_directory(path); }
    ~TempDir() { fs::remove_all(path); }
};

std::map<std::string, std::string> load_config(const fs::path &path) {
    std::ifstream in(path);
    if (!in) throw std::runtime_error(path.string() + ": cannot open");
    std::map<std::string, std::string> cfg;
    auto trim = [](std::string s) {
        s.erase(0, s.find_first_not_of(" \t"));
        s.erase(s.find_last_not_of(" \t") + 1);
        return s;
    };
    for (std::string line; std::getline(in, line);) {
        line = trim(line);
        if (line.empty() || line[0] == '#') continue;
        auto i = line.find('=');
        if (i == std::string::npos) throw std::runtime_error("no = in " + line);
        cfg[trim(line.substr(0, i))] = trim(line.substr(i + 1));
    }
    return cfg;
}

int main() {
    TempDir dir;
    std::ofstream(dir.path / "app.conf") << "# shop settings\nport = 8080\nname = shop\n";
    assert((load_config(dir.path / "app.conf") == std::map<std::string, std::string>{{"name", "shop"}, {"port", "8080"}}));
    std::cout << "ok: loads a config\n";
    try {
        load_config(dir.path / "missing.conf");
        std::cout << "FAIL: no error\n";
    } catch (const std::runtime_error &) {
        std::cout << "ok: missing file\n";
    }
}
