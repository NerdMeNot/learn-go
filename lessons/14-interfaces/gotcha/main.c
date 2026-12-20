#include <stdio.h>

struct age_error { int age; };

static struct age_error out_of_range;

// Returns NULL when the age is fine.
struct age_error *check_age(int age) {
    if (age < 0 || age > 150) {
        out_of_range.age = age;
        return &out_of_range;
    }
    return NULL;
}

// The nearest thing to returning "an error": a pointer to anything.
const void *validate(const char *name, int age) {
    if (name[0] == '\0') return "name is empty";
    if (age == 0) return NULL; // the age is optional
    return check_age(age);
}

int main(void) {
    const void *err = validate("Ana", 30);
    if (err != NULL) {
        printf("invalid\n");
    } else {
        printf("valid\n");
    }
    return 0;
}
