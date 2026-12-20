// The C++ habit: a guard object whose destructor runs when its scope ends,
// here at the end of each loop iteration.
#include <iostream>

struct File {
    int id;
    explicit File(int i) : id(i) { std::cout << "open " << id << "\n"; }
    ~File() { std::cout << "close " << id << "\n"; }
};

int main() {
    for (int i = 1; i <= 3; i++) {
        File f(i);
        std::cout << "use " << f.id << "\n";
    }
    std::cout << "end of main\n";
}
