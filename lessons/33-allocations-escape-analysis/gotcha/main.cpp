#include <cstdio>
#include <cstdlib>
#include <new>

static int news; // count every allocation made through operator new
void *operator new(std::size_t n) { news++; if (void *p = std::malloc(n)) return p; throw std::bad_alloc(); }
void operator delete(void *p) noexcept { std::free(p); }
void operator delete(void *p, std::size_t) noexcept { std::free(p); }

static bool debug_on = false; // debug logging is off

template <typename... Args>
void debugf(const char *format, Args... args) { // each argument keeps its own type
    if (!debug_on) return;
    std::fprintf(stderr, format, args...);
}

int main() {
    for (int id = 1000; id < 2000; id++) debugf("processing order %d\n", id);
    std::printf("allocations by 1,000 calls: %d\n", news);
}
