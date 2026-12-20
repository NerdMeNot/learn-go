#include <any>
#include <cstdio>
#include <cstdlib>
#include <memory>
#include <new>
#include <vector>

static int news; // count every allocation made through operator new
void *operator new(std::size_t n) { news++; if (void *p = std::malloc(n)) return p; throw std::bad_alloc(); }
void operator delete(void *p) noexcept { std::free(p); }
void operator delete(void *p, std::size_t) noexcept { std::free(p); }

struct Point { int x, y; };

int main() {
    int n = 7;
    std::vector<std::unique_ptr<Point>> kept;
    kept.reserve(1000);
    std::any boxed;

    news = 0;
    for (int i = 0; i < 1000; i++) { Point p{n, n}; n = p.x + p.y - n; }
    std::printf("heap allocations per call:\n");
    std::printf("  value used and dropped:   %d\n", news / 1000);

    news = 0;
    for (int i = 0; i < 1000; i++) kept.push_back(std::make_unique<Point>(n, n));
    std::printf("  make_unique, kept:        %d\n", news / 1000);

    news = 0;
    for (int i = 0; i < 1000; i++) boxed = Point{n, n};
    std::printf("  value stored in std::any: %d\n", news / 1000);
}
