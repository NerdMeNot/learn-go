#include <stdio.h>

// C's standard library has no JSON; projects add a library such as cJSON or
// jansson. This program fills the struct itself and writes the JSON by hand.
struct user {
    const char *name;
    int age;
    const char *tags[2];
};

int main(void) {
    struct user u = {"Ana", 30, {"admin", "dev"}};
    printf("decoded: {name: %s, age: %d} (filled by hand: no parser in C)\n", u.name, u.age);
    printf("next year: %d\n", u.age + 1);

    u.age++;
    printf("encoded: {\"name\":\"%s\",\"age\":%d,\"tags\":[\"%s\",\"%s\"]}\n", u.name, u.age, u.tags[0], u.tags[1]);
    return 0;
}
