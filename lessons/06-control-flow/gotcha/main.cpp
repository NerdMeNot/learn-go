#include <iostream>

enum class Command { Add, Quit };

int main() {
    // switch takes integers and enums, not strings.
    Command commands[] = {Command::Add, Command::Add, Command::Quit, Command::Add};
    int added = 0;
    for (Command cmd : commands) {
        switch (cmd) {
        case Command::Add:
            added++;
            break;
        case Command::Quit:
            std::cout << "quitting\n";
            break; // stop reading commands
        }
    }
    std::cout << "added: " << added << "\n";
}
