#include <filesystem>
#include <fstream>
#include <iostream>
#include <iterator>
#include <string>
#include <system_error>

std::string load_config(const std::string& path) {
    if (!std::filesystem::exists(path)) {
        throw std::filesystem::filesystem_error("load config", path,
            std::make_error_code(std::errc::no_such_file_or_directory));
    }
    std::ifstream f(path, std::ios::binary);
    return {std::istreambuf_iterator<char>(f), {}};
}

int main() {
    std::string data;
    try {
        data = load_config("app.json");
    } catch (const std::filesystem::filesystem_error& e) {
        if (e.code() != std::errc::no_such_file_or_directory) throw;
        std::cout << "level=WARN msg=\"using default config\" err=\"" << e.what() << "\"\n";
        data = "{}";
    }
    std::cout << "level=INFO msg=started config_bytes=" << data.size() << " port=8080\n";
}
