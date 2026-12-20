#include <cstdio>
#include <memory>

static int destroyed;

struct Buffer {
    char bytes[1024];
    ~Buffer() { destroyed++; } // runs at the end of each scope: RAII
};

int main() {
    for (int i = 0; i < 400000; i++) {
        auto b = std::make_unique<Buffer>();
        b->bytes[0] = 1;
    } // freed here, every time
    std::printf("collector: none; destructors run: %d\n", destroyed);
}
