#include <cstdio>
#include <fstream>
#include <span>
#include <string>
#include <unistd.h>
#include <vector>

static long rss_mb() {
    long size = 0, resident = 0;
    std::ifstream("/proc/self/statm") >> size >> resident;
    return resident * sysconf(_SC_PAGESIZE) >> 20;
}

int main() {
    std::vector<std::vector<char>> files; // the owners of the bytes
    std::vector<std::span<const char>> headers;
    for (int i = 0; i < 100; i++) {
        files.emplace_back(1 << 20, char(i)); // a 1 MiB file, read whole
        headers.emplace_back(files.back().data(), 64); // a view: owns nothing
    }
    std::printf("spans into the files, RSS 100 MB or more: %s\n", rss_mb() >= 100 ? "yes" : "no");

    std::vector<std::string> copies;
    for (auto h : headers) copies.emplace_back(h.begin(), h.end()); // own the 64 bytes
    headers.clear();
    files.clear();
    files.shrink_to_fit(); // each 1 MiB buffer is freed here
    std::printf("after copying out and freeing, RSS under 10 MB: %s\n", rss_mb() < 10 ? "yes" : "no");
}
