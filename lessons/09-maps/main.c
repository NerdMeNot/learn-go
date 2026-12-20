#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

// The C standard library has no map. A small array of pairs, searched in
// order, stands in for one here; a real program would use a hash table
// library, or POSIX hsearch.
struct pair { const char *key; int value; };
static struct pair ages[8];
static int len = 0;

static struct pair *find(const char *key) {
    for (int i = 0; i < len; i++)
        if (strcmp(ages[i].key, key) == 0) return &ages[i];
    return NULL;
}

static void set(const char *key, int value) {
    struct pair *p = find(key);
    if (p) p->value = value;
    else ages[len++] = (struct pair){key, value};
}

static void delete(const char *key) {
    struct pair *p = find(key);
    if (p) *p = ages[--len];
}

static int cmp(const void *a, const void *b) {
    return strcmp(((const struct pair *)a)->key, ((const struct pair *)b)->key);
}

int main(void) {
    set("ana", 30);
    set("bo", 25);
    set("cy", 41);

    printf("ana: %d\n", find("ana")->value);
    struct pair *zed = find("zed"); // NULL when missing
    printf("zed: %d\n", zed ? zed->value : 0);

    bool ok = zed != NULL;
    printf("zed there? %s %d\n", ok ? "true" : "false", ok ? zed->value : 0);

    delete("bo");
    printf("len: %d\n", len);

    qsort(ages, len, sizeof ages[0], cmp);
    for (int i = 0; i < len; i++) printf("%s %d\n", ages[i].key, ages[i].value);
    return 0;
}
