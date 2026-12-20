#include <stdio.h>
#include <string.h>

// C has no HTTP library in its standard. A handler written as a function from a request
// to a response can be tested the way Go's httptest.NewRecorder tests one: call it.
struct response {
    int status;
    char content_type[32];
    char body[128];
};

static void greet(const char *name, struct response *res) {
    if (name == NULL || *name == '\0') {
        res->status = 400;
        strcpy(res->content_type, "text/plain");
        strcpy(res->body, "name is required\n");
        return;
    }
    res->status = 200;
    strcpy(res->content_type, "application/json");
    snprintf(res->body, sizeof res->body, "{\"greeting\":\"hello, %s\"}", name);
}

static void check(const char *name, int ok) { printf("%s: %s\n", ok ? "ok" : "FAIL", name); }

int main(void) {
    struct response res;
    greet("Ada", &res);
    check("greet status", res.status == 200);
    check("greet content type", strcmp(res.content_type, "application/json") == 0);
    check("greet body", strcmp(res.body, "{\"greeting\":\"hello, Ada\"}") == 0);
    greet("", &res);
    check("no name", res.status == 400);
    return 0;
}
