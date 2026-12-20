#include <stdio.h>
#include <string.h>

/* C has no interfaces: a struct of function pointers plays the part,
   with a pointer to the data each function works on. */
struct line_writer {
    void (*write_string)(void *self, const char *s);
    void *self;
};

static void report(struct line_writer w, const char **items, int n) {
    char line[64];
    for (int i = 0; i < n; i++) {
        snprintf(line, sizeof line, "%d. %s\n", i + 1, items[i]);
        w.write_string(w.self, line);
    }
}

static void file_write(void *self, const char *s) { fputs(s, (FILE *)self); }

struct builder { char text[256]; };
static void builder_write(void *self, const char *s) {
    struct builder *b = self;
    strncat(b->text, s, sizeof b->text - strlen(b->text) - 1);
}

int main(void) {
    const char *items[] = {"plug", "socket"};

    report((struct line_writer){file_write, stdout}, items, 2);

    struct builder b = {""};
    report((struct line_writer){builder_write, &b}, items, 2);
    printf("the builder holds %zu bytes\n", strlen(b.text));
    return 0;
}
