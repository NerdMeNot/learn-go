#include <stdio.h>
#include <stdlib.h>
#include <string.h>

struct player { const char *name; int score; };

static int by_rank(const void *pa, const void *pb) {
    const struct player *a = pa, *b = pb;
    if (a->score != b->score) return (b->score > a->score) - (b->score < a->score);
    return strcmp(a->name, b->name); // equal scores by name
}

static int by_value(const void *pa, const void *pb) {
    int a = *(const int *)pa, b = *(const int *)pb;
    return (a > b) - (a < b);
}

int main(void) {
    struct player players[] = {{"cy", 70}, {"ana", 90}, {"bo", 70}, {"di", 85}};
    qsort(players, 4, sizeof players[0], by_rank);
    printf("ranked:");
    for (int i = 0; i < 4; i++) printf(" %s:%d", players[i].name, players[i].score);
    printf("\n");

    int scores[] = {70, 90, 70, 85};
    int n = 4;
    qsort(scores, n, sizeof scores[0], by_value);
    printf("sorted: %d %d %d %d\n", scores[0], scores[1], scores[2], scores[3]);
    int key = 85;
    int *hit = bsearch(&key, scores, n, sizeof scores[0], by_value);
    printf("85 at index %ld\n", hit ? (long)(hit - scores) : -1L);
    int has = 0;
    for (int i = 0; i < n; i++) has |= scores[i] == 100;
    printf("has 100? %s\n", has ? "true" : "false");
    printf("min, max: %d %d\n", scores[0], scores[n - 1]); // sorted, so the ends

    int unique = 0; // drop neighbours that repeat, as Go's slices.Compact does
    for (int i = 0; i < n; i++)
        if (i == 0 || scores[i] != scores[i - 1]) scores[unique++] = scores[i];
    printf("unique:");
    for (int i = 0; i < unique; i++) printf(" %d", scores[i]);
    printf("\n");
    // C has no map type; the Maps lesson shows a small stand-in.
    return 0;
}
