#include <stdio.h>

enum command { ADD, QUIT };

int main(void) {
    // C's switch takes integers, so the commands are an enum here.
    enum command commands[] = {ADD, ADD, QUIT, ADD};
    int added = 0;
    for (int i = 0; i < 4; i++) {
        switch (commands[i]) {
        case ADD:
            added++;
            break;
        case QUIT:
            printf("quitting\n");
            break; // stop reading commands
        }
    }
    printf("added: %d\n", added);
    return 0;
}
