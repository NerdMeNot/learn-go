#include <filesystem>
#include <fstream>
#include <iostream>
#include <system_error>

std::uintmax_t load_config(const std::filesystem::path& path) {
    return std::filesystem::file_size(path); // throws filesystem_error, with an error code
}

int main() {
    try {
        auto size = load_config("app.json");
        std::cout << "config: " << size << " bytes\n";
    } catch (const std::filesystem::filesystem_error& e) {
        if (e.code() == std::errc::no_such_file_or_directory)
            std::cout << "no config file, using defaults\n";
        else
            std::cout << "giving up: " << e.what() << "\n";
    }
}
