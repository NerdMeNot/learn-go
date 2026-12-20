#include <cstdio>
#include <fstream>
#include <memory>
#include <unistd.h>
#include <vector>

static long rss_mb() {
    long size = 0, resident = 0;
    std::ifstream("/proc/self/statm") >> size >> resident;
    return resident * sysconf(_SC_PAGESIZE) >> 20;
}

static const char *size(long mb) { return mb < 50 ? "under 50 MB" : "150 MB or more"; }

int main() {
    {
        std::vector<std::unique_ptr<std::vector<char>>> cache;
        for (int i = 0; i < 200000; i++) cache.push_back(std::make_unique<std::vector<char>>(1024, char(i))); // 200 MB
        std::printf("during the spike, RSS: %s\n", size(rss_mb()));
    } // every buffer is deleted here
    std::printf("after the scope ends, RSS: %s\n", size(rss_mb()));
}
