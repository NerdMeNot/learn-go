#include <math.h>
#include <stdio.h>

// C has no interfaces. The usual stand-in is a struct holding a pointer to
// the data and a table of function pointers, which is close to what a Go
// interface value is underneath.
struct shape {
    const void *self;
    double (*area)(const void *self);
};

struct rect { double w, h; };
struct circle { double r; };

double rect_area(const void *p) {
    const struct rect *r = p;
    return r->w * r->h;
}

double circle_area(const void *p) {
    const struct circle *c = p;
    return M_PI * c->r * c->r;
}

double total(const struct shape *shapes, int n) {
    double sum = 0;
    for (int i = 0; i < n; i++) sum += shapes[i].area(shapes[i].self);
    return sum;
}

int main(void) {
    struct rect r = {3, 4};
    struct circle c = {1};
    struct shape shapes[] = {{&r, rect_area}, {&c, circle_area}};
    for (int i = 0; i < 2; i++) printf("area: %.2f\n", shapes[i].area(shapes[i].self));
    printf("total: %.2f\n", total(shapes, 2));
    return 0;
}
