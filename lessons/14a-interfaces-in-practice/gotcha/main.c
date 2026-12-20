#include <stdbool.h>
#include <stdio.h>
#include <string.h>

/* A writer is a table of function pointers; flush may be NULL. */
struct writer {
    void (*write)(void *self, const char *s);
    void (*flush)(void *self);
    void *self;
};

struct response { char body[64]; bool flushed; };
static void response_write(void *self, const char *s) {
    struct response *r = self;
    strncat(r->body, s, sizeof r->body - strlen(r->body) - 1);
}
static void response_flush(void *self) { ((struct response *)self)->flushed = true; }

/* Wraps a writer to remember the status code. Its table fills in write
   and leaves flush empty, like a wrapper written before flush existed. */
struct status_recorder { struct writer inner; int status; };
static void recorder_write(void *self, const char *s) {
    struct status_recorder *r = self;
    r->inner.write(r->inner.self, s);
}

static void events(struct writer w) {
    w.write(w.self, "event: 1\n");
    if (w.flush) w.flush(w.self);
}

static void log_status(void (*handler)(struct writer), struct writer w) {
    struct status_recorder rec = {w, 200};
    handler((struct writer){recorder_write, NULL, &rec});
    printf("status: %d\n", rec.status);
}

int main(void) {
    struct response r = {"", false};
    log_status(events, (struct writer){response_write, response_flush, &r});
    printf("flushed: %s\n", r.flushed ? "true" : "false");
    return 0;
}
