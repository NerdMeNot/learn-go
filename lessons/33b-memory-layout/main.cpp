#include <cstddef>
#include <cstdint>
#include <cstdio>

struct Loose { bool active; std::int64_t id; bool admin; };  // declaration order, as in C
struct Tight { std::int64_t id; bool active; bool admin; };

int main() {
    std::printf("Loose: %zu bytes, align %zu; id at offset %zu\n", sizeof(Loose), alignof(Loose), offsetof(Loose, id));
    std::printf("Tight: %zu bytes, align %zu; id at offset %zu\n", sizeof(Tight), alignof(Tight), offsetof(Tight, id));
}
